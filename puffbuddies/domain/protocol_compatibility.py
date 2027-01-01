"""PuffBuddies consumer-side compatibility checks; no network or signing authority."""

PAYMENT_STATUS_NAMES = (
    "NONE", "SUBMITTED", "INCLUDED", "CERTIFIED", "FINALIZED", "SETTLED",
    "REFUNDED", "PARTIALLY_REFUNDED", "FAILED",
)


def positive_uint(value: int, bits: int) -> bool:
    return type(value) is int and 0 < value < 2 ** bits


def registry_release_matches(*, observed_chain: int, expected_chain: int,
                             observed_revision: int, approved_revision: int) -> bool:
    """Publication revision is a uint32, distinct from protocol/interface versions."""
    return (positive_uint(observed_chain, 256) and positive_uint(expected_chain, 256)
            and observed_chain == expected_chain
            and positive_uint(observed_revision, 32)
            and positive_uint(approved_revision, 32)
            and observed_revision == approved_revision)


def payment_status_name(value: int) -> str:
    """Decode the current PaymentRegistry420.Status ordinal without coercion."""
    if type(value) is not int or not 0 <= value < len(PAYMENT_STATUS_NAMES):
        raise ValueError("unknown canonical payment status")
    return PAYMENT_STATUS_NAMES[value]


def valid_refund_accounting(settlement_amount: int, tip_amount: int, refunded_amount: int) -> bool:
    """PaymentRegistry420 counts refunds against settlement plus tip."""
    values = (settlement_amount, tip_amount, refunded_amount)
    return (all(type(value) is int and 0 <= value < 2 ** 256 for value in values)
            and settlement_amount + tip_amount < 2 ** 256
            and refunded_amount <= settlement_amount + tip_amount)


def verifier_release_matches(*, observed_version: str, observed_scheme: str,
                             approved_version: str, approved_scheme: str) -> bool:
    """Compare private verifier configuration, not the Identity contract version."""
    values = (observed_version, observed_scheme, approved_version, approved_scheme)
    return (all(isinstance(value, str) and bool(value.strip()) for value in values)
            and observed_version == approved_version and observed_scheme == approved_scheme)
