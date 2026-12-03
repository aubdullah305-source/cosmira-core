# COSMIRA Genesis Allocation

**Status: Draft proposal — maximum supply preference set to 1 billion CMR; no addresses or spendable allocations approved.**

## Objective

Define a deterministic, auditable method for initializing the proposed CMR supply. The design must be identical for every validating node and must not permit later unauthorized issuance.

## Proposed supply

- Total: 1,000,000,000 CMR (1 billion).
- Decimals: 6.
- Smallest unit: 0.000001 CMR.
- Total smallest units: 1,000,000,000,000,000 (10^15).

This replaces the earlier 1 trillion CMR proposal.

## Draft allocation schedule

The percentages below are a discussion proposal only. Amounts are recalculated for a 1 billion CMR maximum.

| Category | Share | Proposed amount |
|---|---:|---:|
| Ecosystem development | 20% | 200,000,000 CMR |
| Community distribution | 15% | 150,000,000 CMR |
| Merchant/payment ecosystem | 15% | 150,000,000 CMR |
| Founder/core team | 10% | 100,000,000 CMR |
| Security/infrastructure | 10% | 100,000,000 CMR |
| Public reserve | 10% | 100,000,000 CMR |
| Public distribution | 10% | 100,000,000 CMR |
| Strategic partnerships | 10% | 100,000,000 CMR |
| **Total** | **100%** | **1,000,000,000 CMR** |

## Approval gates before implementation

The community must explicitly approve:
1. Each allocation category and percentage.
2. Whether categories are subdivided and the exact amounts.
3. Recipient eligibility and selection rules.
4. Address ownership verification and public disclosure policy.
5. Vesting, lockup, and release schedules.
6. Treasury custody, multisignature threshold, signatories, and recovery process.
7. Independent audit and a public way to verify the genesis state.

No address, private key, or recipient identity should be guessed or generated on behalf of a recipient.

## Technical requirements

The initialization mechanism must create the same UTXO state on every node. Bitcoin's genesis coinbase is specially treated, so simply placing a large amount in the genesis coinbase is not sufficient. The implementation must define a consensus-checked initial allocation mechanism, validate the exact total, reject duplicates, and prove that no additional coins can be created after genesis.

## No launch authorization

This draft does not authorize a mainnet launch, sale, exchange listing, fundraising, custody, or operation of a payment/banking service. Build and test on a non-value test network first, obtain independent security review, and obtain qualified Bangladesh legal/regulatory advice before any real-money activity.
