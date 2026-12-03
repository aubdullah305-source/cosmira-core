# COSMIRA (CMR) Monetary Policy

**Status: Draft proposal — not approved for mainnet or deployment.**

## Proposed monetary parameters

- Maximum supply: 1,000,000,000,000 CMR (1 trillion).
- Decimal places: 6.
- Smallest unit: 0.000001 CMR.
- Proposed issuance: one-time genesis allocation only.
- Proposed future issuance: none.
- Proposed block subsidy: zero.
- Proposed miner compensation: transaction fees only.

These parameters are design proposals. They must be reviewed through implementation tests, security analysis, economic analysis, and the governance process before activation.

## Arithmetic and implementation requirements

All monetary values must use integer smallest units. The implementation must prove that the maximum supply and every valid intermediate calculation fit the chosen integer type. Review serialization, wallet balances, RPC interfaces, fee calculations, transaction validation, database storage, and tests. Do not assume changing a single maximum-money constant is sufficient.

With six decimal places, the proposed maximum supply corresponds to 10^18 smallest units.

## Draft allocation model

The following allocation is an **unapproved discussion proposal**, not an instruction to create spendable outputs or publish recipient addresses.

| Category | Share | Amount |
|---|---:|---:|
| Ecosystem development | 20% | 200,000,000,000 CMR |
| Community distribution | 15% | 150,000,000,000 CMR |
| Merchant/payment ecosystem | 15% | 150,000,000,000 CMR |
| Founder/core team | 10% | 100,000,000,000 CMR |
| Security/infrastructure | 10% | 100,000,000,000 CMR |
| Public reserve | 10% | 100,000,000,000 CMR |
| Public distribution | 10% | 100,000,000,000 CMR |
| Strategic partnerships | 10% | 100,000,000,000 CMR |
| **Total** | **100%** | **1,000,000,000,000 CMR** |

No recipient, wallet address, vesting contract, or allocation output is finalized. Team vesting and reserve custody require separate public rules and independent review.

## Security and economic warning

A proof-of-work chain with no block subsidy relies on transaction fees to compensate miners. At launch, fee demand may be too low to provide adequate security. This is a critical unresolved design risk; do not launch a public-value network until it has been modelled, tested, and independently reviewed.

## Change control

Any change to supply, decimals, issuance, fees, or allocation rules must be documented as a proposed COSMIRA Improvement Proposal (CIP), reviewed publicly, implemented with tests, and adopted by users and node operators through software upgrades. A document or token poll alone cannot change consensus rules.
