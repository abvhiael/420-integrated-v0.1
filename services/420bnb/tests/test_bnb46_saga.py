"""BNB-4.6 deterministic saga and economic boundary tests."""
import importlib.util
from decimal import Decimal
import pytest
from pathlib import Path

spec = importlib.util.spec_from_file_location(
    "bnb_booking_saga", Path(__file__).resolve().parents[1] / "booking_saga.py")
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
project = module.project_saga

BASE = dict(reservation_state="confirmed", hold_state="confirmed",
            intent_state="finalized", payment_id="pay-1",
            split=dict(captured=100, host=75, platform=15, developer=5, retained=5),
            disbursements=[])


def test_valid_conserved_projection_is_not_a_payment_authority():
    result = project(**BASE)
    assert result["confirmation_verified"] is True
    assert result["remaining_amount"] == "100"
    assert result["bnb_custody"] is False
    assert result["pay_reconciliation_owner"] == "420Pay"


def test_overallocation_and_invalid_splits_fail_closed():
    bad = dict(BASE, disbursements=[dict(kind="host", amount=76, state="reserved")])
    assert project(**bad)["reason"] == "ECONOMIC_OVERALLOCATION"
    assert project(**dict(BASE, split=dict(BASE["split"], host=76)))["reason"] == "SPLIT_NOT_CONSERVED"


def test_conflicting_finality_and_late_receipt_fail_closed():
    assert project(**dict(BASE, intent_state="pending"))["reason"] == "CONFIRMATION_EVIDENCE_MISMATCH"
    assert project(**dict(BASE, reservation_state="cancelled"))["reason"] == "LATE_FINALITY_RECOVERY"
    assert project(**dict(BASE, reservation_state="recovery_required"))["reason"] == "PAY_RECOVERY_REQUIRED"


def test_duplicate_failed_disbursement_does_not_allocate():
    result = project(**dict(BASE, disbursements=[
        dict(kind="host", amount=70, state="finalized"),
        dict(kind="refund", amount=30, state="failed")]))
    assert result["committed_amount"] == "70"
    assert result["remaining_amount"] == "30"


def test_absent_pay_evidence_does_not_confirm():
    result = project(reservation_state="payment_pending", hold_state="held",
                     intent_state=None, payment_id=None, split=None, disbursements=[])
    assert result["confirmation_verified"] is False
    assert result["captured_amount"] is None


def test_unknown_state_and_operation_fail_closed():
    assert project(**dict(BASE, reservation_state="disputed"))["reason"] == "UNKNOWN_BOOKING_STATE"
    assert project(**dict(BASE, disbursements=[
        dict(kind="unknown", amount=1, state="reserved")]))["reason"] == "UNKNOWN_PAY_OPERATION"


def test_reorg_does_not_release_financial_or_inventory_authority():
    result = project(**dict(BASE, reservation_state="recovery_required",
                            intent_state="recovery_required"))
    assert result["reason"] == "PAY_RECOVERY_REQUIRED"
    assert result["confirmation_verified"] is False
    assert result["bnb_custody"] is False


def test_refund_cannot_overdraw_captured_balance():
    result = project(**dict(BASE, disbursements=[
        dict(kind="refund", amount=101, state="reserved")]))
    assert result["reason"] == "ECONOMIC_OVERALLOCATION"


def test_disputed_payout_must_not_be_assumed_settled():
    result = project(**dict(BASE, disbursements=[
        dict(kind="host", amount=75, state="reserved")]))
    assert result["committed_amount"] == "75"
    assert result["remaining_amount"] == "25"
    assert result["confirmation_verified"] is True


def test_finalized_and_reserved_refunds_never_double_count():
    result = project(**dict(BASE, disbursements=[
        dict(kind="refund", amount=20, state="reserved"),
        dict(kind="refund", amount=10, state="finalized"),
        dict(kind="host", amount=30, state="finalized")]))
    assert result["refund_committed_amount"] == "30"
    assert result["refund_finalized_amount"] == "10"
    assert result["refund_reserved_amount"] == "20"
    assert result["payout_finalized_amount"] == "30"
    assert result["remaining_amount"] == "40"


def test_signed_revocation_history_blocks_stale_confirmed_projection():
    for code in ("reorg", "finality_revoked"):
        result = project(**dict(BASE, pay_failures=[code]))
        assert result["reason"] == "PAY_FINALITY_REVOKED"
        assert result["confirmation_verified"] is False


def test_ambiguous_settlement_evidence_never_claims_provider_dispute_resolution():
    result = project(**dict(BASE, pay_failures=["settlement_failed"]))
    assert result["reason"] == "PAY_SETTLEMENT_DISPUTED"
    assert result["confirmation_verified"] is False
    assert project(**dict(BASE, pay_failures=["arbitrary"]))["reason"] == "UNKNOWN_PAY_FAILURE"


def test_pay_case_open_freezes_confirmation_without_reversing_pay_finality():
    evidence=project(**dict(BASE,pay_cases=[
        {"state":"opened","resolution":None,"payout_release_authorized":False}]))
    assert evidence["state"]=="disputed"
    assert evidence["reason"]=="PAY_CASE_PENDING"
    assert evidence["confirmation_verified"] is False
    assert evidence["payment_finalized"] is True


def test_pay_case_resolved_upheld_requires_explicit_pay_payout_release():
    blocked=project(**dict(BASE,pay_cases=[
        {"state":"resolved","resolution":"upheld","payout_release_authorized":False}]))
    assert blocked["confirmation_verified"] is False
    assert blocked["reason"]=="PAYOUT_FROZEN_AFTER_REFUND"
    released=project(**dict(BASE,pay_cases=[
        {"state":"resolved","resolution":"upheld","payout_release_authorized":True}]))
    assert released["state"]=="confirmed"
    assert released["confirmation_verified"] is True


def test_pay_finalized_partial_refund_remains_distinct_from_dispute_and_full_refund():
    partial=project(**dict(BASE,disbursements=[
        {"kind":"refund","state":"finalized","amount":20}],
        pay_cases=[{"state":"resolved","resolution":"refund_completed",
                    "payout_release_authorized":False}]))
    assert partial["state"]=="partially_refunded"
    assert partial["refund_finalized_amount"]=="20"
    assert partial["reason"]=="PAYOUT_FROZEN_AFTER_REFUND"
    full=project(**dict(BASE,disbursements=[
        {"kind":"refund","state":"finalized","amount":100}],
        pay_cases=[{"state":"resolved","resolution":"refund_completed",
                    "payout_release_authorized":False}]))
    assert full["state"]=="refunded"
    assert full["remaining_amount"]=="0"


# BNB-R12: strict independent validation of every economic amount.
INVALID_AMOUNTS = [True, False, 1.0, 1.5, float("inf"), float("nan"),
                   Decimal("1.5"), Decimal("NaN"), Decimal("sNaN"),
                   Decimal("Infinity"), Decimal("-0"), Decimal("-1"),
                   -1, 10**77, Decimal("1e1000000"), Decimal("1e-1000000"),
                   "1"*78, "9"*5000, "", "01", "+1", "-0", "-1", " 1",
                   "1 ", "1\\n", "1.0", "1e0", "1_0", "١", "１",
                   None, b"1", [], {}]


@pytest.mark.parametrize("field", ["captured", "host", "platform", "developer", "retained"])
@pytest.mark.parametrize("amount", INVALID_AMOUNTS)
def test_r12_rejects_noncanonical_split_amounts(field, amount):
    result = project(**dict(BASE, split=dict(BASE["split"], **{field: amount})))
    assert result == {"state": "reconciliation_required", "reason": "INVALID_SPLIT",
                      "confirmation_verified": False, "bnb_custody": False}


@pytest.mark.parametrize("state", ["reserved", "finalized", "failed"])
@pytest.mark.parametrize("amount", INVALID_AMOUNTS + [0, "0", Decimal(0)])
def test_r12_rejects_noncanonical_disbursements(state, amount):
    result = project(**dict(BASE, disbursements=[dict(kind="refund", amount=amount, state=state)]))
    assert result == {"state": "reconciliation_required", "reason": "INVALID_DISBURSEMENT",
                      "confirmation_verified": False, "bnb_custody": False}


@pytest.mark.parametrize("convert", [int, str, Decimal])
def test_r12_exact_types_and_upper_bound_preserve_conservation(convert):
    maximum = 10**77 - 1
    split = dict(captured=maximum, host=maximum-1, platform=1, developer=0, retained=0)
    result = project(**dict(BASE, split={k: convert(v) for k,v in split.items()},
                            disbursements=[dict(kind="host", amount=convert(maximum-1), state="finalized"),
                                           dict(kind="refund", amount=convert(1), state="reserved")]))
    assert result["captured_amount"] == str(maximum)
    assert result["committed_amount"] == str(maximum)
    assert result["remaining_amount"] == "0"
    assert result["refund_reserved_amount"] == "1"
    assert result["bnb_custody"] is False
    over = project(**dict(BASE, split={k: convert(v) for k,v in split.items()},
                          disbursements=[dict(kind="host", amount=convert(maximum), state="reserved")]))
    assert over["reason"] == "ECONOMIC_OVERALLOCATION"


def test_r12_postgres_integral_decimal_and_zero_allocation():
    result = project(**dict(BASE, split=dict(captured=Decimal("100.00"), host=Decimal("100"),
                                               platform="0", developer=0, retained=Decimal(0)),
                            disbursements=[dict(kind="host", amount=Decimal("100.000"), state="finalized")]))
    assert result["remaining_amount"] == "0"
    assert result["confirmation_verified"] is True
