# GROW-R07 — Separate real-hardware acceptance register

Status: NOT EXECUTED — no commissioned physical device, traceable calibration certificate or live private deployment available in this assignment. Simulated TLS device tests are not physical validation. No actuation is permitted.

| ID | Real-hardware criterion | Required evidence | Status |
|---|---|---|---|
| HW-01 | Device identity and secure key custody | Device model/serial, owner-approved registration, key storage and rotation record | NOT EXECUTED |
| HW-02 | Network TLS and signed reading transport | Verified endpoint certificate, real signed observation, receipt and durable DB provenance | NOT EXECUTED |
| HW-03 | Traceable calibration for each metric | Certificate/reference, reference instrument, uncertainty and measurement comparison | NOT EXECUTED |
| HW-04 | Faulty or out-of-range sensor output | Disconnected probe, invalid signal, rejection and no misleading fresh status | NOT EXECUTED |
| HW-05 | Disconnect, power loss, reboot and reconnect | Observed timeout, no false freshness, persisted device sequence, new credential when counter is lost | NOT EXECUTED |
| HW-06 | Duplicate/replayed/forged real packet | Rejection evidence across restart and revocation | NOT EXECUTED |
| HW-07 | Equipment observation isolation | Facility/zone/tenant separation, read-only measurement and no command channel | NOT EXECUTED |
| HW-08 | Physical safety and local manual override | Independent inspection of read-only integration; no actuator connectivity or energization from 420Grow | NOT EXECUTED |

Each future record must identify device, facility, zone, exact qualified software, firmware, operator, time, evidence digest and independent reviewer. Live provider prerequisites remain R16. This register does not authorize physical controls, commissioning, or an overall GO.
