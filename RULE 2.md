# Executive Summary

India treats crypto and NFTs as **Virtual Digital Assets (VDAs)** under the Income-tax Act.  A 30% tax applies on *any income from transfer of a VDA*, with only acquisition cost allowed as deduction and **no set‑off or carryforward of losses**【9†L215-L223】【9†L224-L232】.  Virtual currencies (Bitcoin, etc.) and NFTs (non‑fungible tokens) are explicitly included in the legal definition of VDAs【11†L1544-L1552】【60†L25-L33】.  The buyer (exchange/platform) must withhold 1% TDS on payments for VDAs above prescribed thresholds【19†L434-L442】【19†L445-L453】.  In practice, crypto/NFT gains are reported via a dedicated “Schedule VDA” in ITR‑2/3 and taxed at 30%【63†L450-L454】.  Losses on crypto cannot offset other income or be carried forward【9†L224-L232】.  GST and FEMA treatment remain unclear: no formal GST rule exists (industry proposals suggest treating crypto trades as “supply of software” at 18% GST, see below), and trans-border crypto flows may violate FEMA (enforcement action has been taken under FEMA against exchanges and investors)【37†L34-L42】【54†L163-L172】.  

Regulators impose strict **KYC/AML and reporting** rules. Crypto exchanges must register as Reporting Entities with FIU‑IND (PMLA) and maintain full audit trails【44†L1-L6】【46†L210-L216】.  From FY2026‑27, new regimes tighten reporting: Section 285BAA (effective April 2026) mandates domestic exchanges report large crypto transactions with KYC【65†L1-L4】【65†L7-L10】, and from 2027 India will receive foreign-exchange data under the OECD Crypto-Asset Reporting Framework (CARF)【64†L106-L115】【65†L1-L4】.  Exchanges must also preserve records for years (per PMLA rules) and can face heavy penalties for non-compliance.  

This report details the **taxation and regulatory framework** for crypto/NFTs in India, including Income-tax laws (Income-tax Act and Finance Acts 2022–2024), CBDT notifications, GST/FEMA/RBI/SEBI guidance, NFT-specific issues, compliance requirements, and practical design of a crypto tax-reporting system.  It highlights open questions (e.g. GST on crypto/NFTs, valuation of DeFi instruments) and provides data‑model diagrams and tables to support implementation. 

## 1. Income-tax Statutory Framework for Virtual Assets

- **Definition:**  Section 2(47A) of the Income-tax Act defines “virtual digital asset” broadly to include any cryptographically-generated information, code, number or token (other than fiat) that represents value, **including NFTs or similar tokens**【11†L1544-L1552】.  By notification, the government has **excluded** ordinary gift cards, reward points and subscription credits from this definition【59†L13-L21】.  NFTs are confirmed as VDAs; however, *NFTs tied to a legally enforceable transfer of a real (tangible) asset are excluded*【60†L25-L33】 (e.g. a token representing legally owned property).  

- **Tax Rate (Section 115BBH):**  Effective FY2022–23, any *income from transfer of a VDA* is taxed at **30%** under Section 115BBH【9†L215-L223】.  Income tax is computed by charging 30% on the VDA‑gain portion, plus normal tax on the remainder of income【9†L215-L223】.  No deductions (other than **cost of acquisition**) are allowed for computing VDA gains【9†L224-L232】.  Applicable surcharge and cess apply (currently maximum ~25% surcharge plus 4% cess)【63†L445-L454】, so the all‑in rate has been about 36.75% historically, but Budget 2023 capped surcharge at 25% for all, including crypto.  

- **Classification (Capital vs Business):**  Under 115BBH, *any transfer* of a VDA is taxed at 30% regardless of whether it is a capital asset or business stock.  Thus a crypto sale, NFT sale or swap is effectively a capital-gains event at 30%.  If crypto/NFT is held as business inventory, *sales profit still falls under 115BBH*.  Other crypto-related income (mining rewards, staking interest, airdrops, etc.) that do *not* involve a “transfer” may be taxed as ordinary income (business income or “other sources”) at normal slab rates.  

- **Loss set-off:**  **No loss set-off or carryforward.**  Section 115BBH expressly prohibits setting off any losses from VDA transfers against any other income, and disallows carrying forward VDA losses【9†L224-L232】.  In effect, crypto losses cannot reduce taxes on other income in the same or future years. 

- **Cost Basis and Valuation:**  The cost of acquisition of a VDA is allowed, but no indexation or other expense is deductible【9†L224-L232】.  In practice, systems must record the INR-equivalent purchase price of each asset.  Currency conversion is based on the **spot rate on the transaction date**; for coins held from pre-crypto era the RBI reference or exchange rate at acquisition is used.  (One industry guide assumes that “transaction value in rupees or the equivalent of any free‑convertible foreign currency will be used” to value crypto【54†L139-L147】.)  Common accounting methods (FIFO, LIFO, weighted average) can be used to match disposals to cost basis; Indian law does not mandate one method, but FIFO is prudent.  

- **Withholding (TDS):**  Finance Act 2022 added Section 194S (effective 1 Jul 2022) requiring *purchasers* of a VDA to deduct 1% TDS on payment consideration to a resident seller【19†L434-L442】.  No TDS is required if the annual payment ≤₹10,000 by a regular person (≤₹50,000 if the buyer is a “specified person” such as a small individual/HUF)【19†L434-L442】【19†L445-L453】.  The rate is 1% (no surcharge on TDS).  The payer must furnish TDS returns (Form 26QE) and PAN/Aadhaar details of both parties.  Non-resident sellers may invoke Section 195 (TDS on NR payments) but effectively 194S covers all resident purchases.  (There is currently **no separate TCS** regime for crypto.) 

- **Applicable Section References:**  Key provisions are – Sec 2(47A) (definition of VDA, including NFTs)【11†L1544-L1552】; Sec 115BBH (flat 30% tax on VDA gains, no deductions, no loss set-off)【9†L215-L223】【9†L224-L232】; Sec 194S (1% TDS on VDA purchase payments)【19†L434-L442】【19†L445-L453】.  CBDT notifications have also defined “NFT” and excluded certain tokens (see below). 

- **Finance Act Amendments:**  *Finance Act 2022* (Budget 2022) enacted the above rules for AY2023–24 onward. *Finance Acts 2023–2024* made no change to core VDA tax rates【32†L1490-L1498】, TDS rates or definitions.  (Budget 2023 did reduce surcharges broadly but not specifically for VDAs, and did not amend 115BBH or 194S beyond the existing thresholds【32†L1490-L1498】.)  Budget 2024 did **not alter** crypto tax rates or thresholds【32†L1490-L1498】, though it introduced block-assessment rules (Chapter XIV-B) that now include VDAs in undisclosed income (see compliance section). 

## 2. GST, Customs, FEMA, RBI and SEBI Guidelines

- **GST (Goods & Services Tax):**  There is **no explicit GST notification** for crypto/NFT.  In absence of guidance, tax authorities may treat crypto trading as a *supply of services or goods*.  One law-firm commentary suggests crypto transactions could be taxed under Schedule II as “software supply” at 18%【54†L139-L147】, with exchange fees also attracting 18%.  (For example, an industry proposal posits that buying/selling crypto is akin to software supply, wallet services should register, and cross-border crypto trades attract IGST as imports/exports【54†L139-L147】.)  However, no official rate has been enacted.  Exchanges currently do not charge GST on crypto trades (other than GST on their fees).  **NFTs:**  NFTs might be classified similarly as intangible goods or as digital art.  If a platform sells NFT art or collectibles, GST on the service portion (like marketplace fee) could apply under standard rules.  **Open issue:** Until CBIC amends the GST law (e.g. clarifying in Schedule II), the GST incidence on crypto/NFT trades is uncertain.  

- **Customs:**  Crypto is not legally “currency” under FEMA definitions, so it is not covered as dutiable currency.  No customs duty applies directly to digital coins.  However, cross-border payments for crypto may count as foreign exchange remittances.  Persons have been charged under FEMA for using overseas exchanges without authorization (notably WazirX’s show-cause for ₹2,790 Cr【37†L34-L42】).  Importing hardware wallets is treated like software/hardware imports (likely nil or low duty).  **GST on NFT imports:**  If a digital artwork is imported as an electronically supplied service, IGST could apply, but this is largely theoretical.  

- **FEMA (Foreign Exchange Management Act):**  Since crypto is not an official currency, any foreign crypto trades are effectively foreign exchange transactions not formally permitted.  The government has enforced FEMA rules against crypto exchanges (e.g. seizures of crypto assets under Sec. 37A FEMA【37†L34-L42】).  Individuals sending money to overseas crypto brokers risk falling foul of capital account restrictions.  In practice, REMITTANCE for crypto purchases is often done via cards/Paypal, which RBI’s extant rules do not anticipate.  *Guidance:*  The Ministry of Finance has emphasized that crypto assets are “borderless” and regulation requires global cooperation【37†L16-L24】.  RBI’s stance (see below) reinforces that crypto transactions could implicate FEMA.  

- **RBI (Reserve Bank of India):**  RBI has **not legalized** crypto, but has *cautioned* users and banks.  Multiple RBI circulars (2013, 2017, 2021) warned of crypto risks【37†L40-L49】.  RBI advised regulated banks to apply full **KYC/AML/CFT diligence** on crypto-related transactions and ensure compliance with FEMA for overseas payments【37†L40-L49】.  In 2018 RBI barred banks from dealing with crypto exchanges; this was quashed by the Supreme Court in 2020.  To date, RBI has not issued a framework for crypto custody or trading.  RBI is instead developing the digital rupee (CBDC) and studies international stablecoin regulation.  Effectively, crypto exchanges operate without RBI licenses.  Exchanges must rely on general corporate regulations and the PMLA/SEBI proposals.  

- **SEBI (Markets Regulator):**  SEBI has *not declared crypto as securities or commodities*.  No stock-exchange listing or trading of crypto is permitted.  Crypto exchanges are currently outside SEBI’s purview (they are unregistered and not authorized intermediaries).  However, policymakers have discussed bringing exchanges under SEBI to enforce investor protection and custody standards.  For example, industry reports suggest SEBI may oversee AML/market conduct for Indian crypto exchanges in the future【39†L29-L37】.  *Regulatory gap:* As of now, custody of crypto assets is unregulated; exchanges voluntarily adhere to security and audit practices.  Any tokens classified as securities (e.g. some ICO tokens) could trigger SEBI rules, but no formal classification exists.  

## 3. NFT-Specific Rules

- **Tax Classification:**  NFTs are *explicitly included* in the VDA definition【11†L1554-L1562】【60†L25-L33】.  Thus selling an NFT is treated as transfer of a VDA and taxed under Section 115BBH at 30%.  Whether an NFT is capital asset or not is irrelevant under 115BBH.  If an NFT represents an enforceable transfer of a physical asset (e.g. tokenizing real estate), CBDT has excluded those tokens from VDA【60†L25-L33】.  Otherwise, NFTs are taxed like crypto coins: gains on sale = 30% tax (plus cess)【63†L445-L454】.  

- **Creator Income and Royalties:**  The original creator of an NFT who sells it (for crypto or fiat) makes income from that sale.  This is taxed as VDA income at 30% if payment is in crypto, or as business income if in fiat.  NFT *royalties* (the creator’s percentage of future resales) create ongoing payments.  If royalties are paid in crypto tokens, each such payment is itself a VDA transfer from the marketplace to the creator, taxable at 30% in the hands of the creator (with the creator’s cost basis being the NFT originally received).  If royalties are paid in fiat, they would be taxed as business income or under Section 9 (“royalty” or “other sources” category).  The tax treatment is not definitively settled and could vary: some commentators treat recurring NFT royalties as akin to intellectual property royalties (potentially eligible for lower withholding under DTAA) while others treat them as transfers of value.  **GST/TDS/TCS:**  There is no separate NFT tax law; marketplace fees charged to NFTs (e.g. 2.5% on sales) are standard services subject to 18% GST.  Purchasers paying NFT royalties in India may see TDS under Section 194O (e-commerce transactions) or 194H/J depending on payment form, but practical guidance is lacking.  For now, NFT marketplace operators should treat NFTs like crypto trades for TDS/GST: they should deduct 1% TDS on buyers’ payments (Sec.194S) and collect GST on their commission. 

- **NFT Marketplaces:**  NFT platforms (domestic or offshore) are treated like crypto exchanges.  Indian NFT marketplaces must KYC users, register with FIU, and withhold TDS on sales to residents.  Offshore NFT platforms serving Indians may also fall under PMLA and CARF rules.  As with exchanges, NFTs are not regulated by SEBI or RBI, but could be considered virtual supply for indirect tax.  

## 4. Compliance, Reporting and Record-Keeping

- **Exchange Reporting:**  Domestic crypto/NFT exchanges must collect extensive user data.  In particular, **Section 285BAA (effective FY2026–27)** compels exchanges to report all transactions above a threshold (set by CBDT notification) to tax authorities, including buyer/seller PAN, transaction amount in INR, and KYC data【65†L1-L4】【65†L7-L10】.  This schedule mirrors existing DTAA reports: it requires exchange-wise filing of large crypto trades.  Exchanges also file routine TDS returns for Sec.194S deductions and are expected to furnish audit trails of trades.  *(Note: Section 285BAA is separate from PMLA reporting; it focuses on tax reporting.)*  

- **KYC/AML (PMLA):**  Since 2023, **Virtual Digital Asset Service Providers (VASPs)** are designated as Reporting Entities under the Prevention of Money Laundering Act.  They must register with FIU-IND and submit transaction reports to FIU【44†L1-L6】【46†L210-L216】.  In September 2025, FIU-India issued KYC/AML guidelines for VASP (covering customer ID, AML checks, record retention, etc.)【44†L1-L6】.  The FIU press release notes over 50 crypto platforms have registered; 25 offshore platforms were served notices for non-compliance【46†L210-L216】.  Thus, an Indian crypto exchange must: perform *full KYC* (including Aadhaar verification), file periodic suspicious-transaction reports, and maintain client records (minimum 5–10 years as per FIU rules).  Non-compliance can incur penalties under PMLA (fines and even imprisonment).  

- **Audit Trails and Record Retention:**  Exchanges and traders must maintain detailed logs.  For each transaction, essential fields (user PAN, date/time, token, quantity, counterparty address, fiat value, TDS details) should be stored.  PMLA requires retention of data and identity documents for at least 5–10 years.  For tax audit purposes, clients with high turnover in crypto trading may be subject to tax audit (though currently no special threshold; general audit rules apply).  

- **Tax Returns:**  Individual/firm report of VDA gains: the Income‑tax portal provides a special **Schedule VDA** in ITR‑2 and ITR‑3【63†L450-L454】.  Taxpayers must disclose each crypto/NFT transfer (date, nature, proceeds, cost) in this schedule.  The FAQ clarifies that all VDA gains go under “Capital Gains” (short‑term) at 30%【63†L450-L454】.  For FY2023–24 onward, the return due date remains July 31 (extended as per law) and no separate form beyond ITR‑2/3 is used.  Exchanges often provide Form 26AS reporting of TDS under Sec.194S to help reconciliation.  

- **Payments and TIMELINES:**  Taxpayers should pay the 30% tax via advance installments (as business income) or by self-assessment by the ITR deadline.  TDS deducted (1%) can be claimed as credit.  Failure to file on time invites late-filing penalties under Section 234F.  If TDS is not deducted, Section 271C can levy penalty (up to 200% of TDS) and interest under Sections 234A/B/C applies on unpaid tax.  

- **Penalties:**  Standard income‑tax penalties apply for evasion or defaults.  Notably, the government has added VDAs to the **block assessment** regime: effective 1 Feb 2025, any undisclosed VDAs found in searches/requisitions are charged at 60% tax (sec. 158BC) with 50% penalty【27†L215-L224】.  Non-filing or under-reporting of crypto income can lead to scrutiny under sections 270A, 271AAB, etc.  KYC breaches under PMLA attract separate sanctions (FIU issued show-cause and takedown orders【46†L204-L212】).  

## 5. Data Model and System Implementation

A tax-reporting system for VDAs must track every transaction and derive gains.  The **core data model** includes entities such as **Wallets**, **Tokens**, **Transactions** and **Users**.  For example:

```mermaid
classDiagram
    class User {
        +user_id
        +name
        +PAN
        +KYC_status
    }
    class Wallet {
        +wallet_id
        +chain_id
        +address
        +user_id (FK)
    }
    class Token {
        +token_id
        +symbol
        +contract_address
        +chain_id
        +decimals
        +name
    }
    class Transaction {
        +tx_id
        +timestamp
        +wallet_id (FK)
        +counterparty_address
        +token_id (FK)
        +amount
        +fiat_value
        +tx_type   // e.g. BUY, SELL, TRANSFER, AIRDROP, STAKE
        +txn_hash
        +fees
    }
    User "1" --> "*" Wallet : owns
    Wallet "1" --> "*" Transaction : initiates
    Token "1" --> "*" Transaction : involved_in
```

- **Transactions:**  Store each on‑chain or exchange trade as a row: timestamp, wallet (sender or receiver), token, amount, USD/INR value at that time, transaction hash, and fee.  The `tx_type` field classifies the event (e.g. *BUY*, *SELL*, *TRANSFER*, *AIRDDROP*, *STAKE_REWARD*, *LIQUIDITY_ADD*, *TOKEN_SWAP*).  Transactions will include both debit and credit events for a user.  *Required fields* (per record) include: unique ID, wallets involved, token identifier, quantity, fiat equivalent, date/time, and any related metadata (exchange/tracker).  

- **Wallet/Token Reference:**  Maintain tables of known wallets and tokens.  `Wallet` links to the user’s KYC data.  `Token` includes chain ID, symbol, and contract info (for tokens vs coins).  Chain ID is crucial for multi-chain support.  

- **Price Data:**  The system needs historical price (INR or USD) for each token at transaction time.  Use APIs (CoinGecko, CoinMarketCap, chain explorers) to fetch timestamped prices.  Fiat value (`fiat_value`) should be stored for each transaction.  

- **Edge Cases:**  The system must handle many DeFi cases:
  - *Airdrops/Forks:* Treat as income on receipt.  Record event with `tx_type=AIRDROP`, cost basis = 0 (or market value at receipt if needed).  May be taxed as other income if no transfer (consult tax counsel).
  - *Staking/Lending Rewards:* Similar to interest: record as `STAKE_REWARD` or `LENDING_INCOME`, taxed as business/other income.  Could later be sold (triggering 115BBH).
  - *Liquidity Pools:* If providing liquidity yields LP tokens, track those tokens as new assets.  When removing liquidity, treat underlying asset conversion as trades.
  - *Bridging/Cross-chain:* Typically has two events (lock on one chain, mint on another).  For tax, treat as a *transfer* of one token for another.  The user’s perspective: sold TokenA (tax event) and acquired TokenB (new cost basis).
  - *Token Swaps on DEX:* Record as simultaneous SELL of TokenA and BUY of TokenB.  Compute gain on TokenA disposition, cost basis for TokenB.
  - *Gas Fees:* Token or coin paid as fee (like ETH).  Treat fee payment as sale of that token (small amount sold to miners).  Deduct the value of fees from gross proceeds or record as additional cost.
  - *Token Burns/Mints:* If tokens are burned by protocol, no taxable event (owner just loses asset).  If user mints new token (e.g. wraps coin), it’s like disposing one asset for another – treat accordingly.
  - *Non-crypto Tokens (permissioned coins, reward points):* These may fall outside 115BBH if excluded. E.g. reward points are excluded【59†L13-L21】. No VDA tax on them; treat under normal income/tax rules.

- **Valuation Methods:**  The system should allow different strategies: spot price lookup at TX time (common for crypto tax), VWAP over a period, FIFO/LIFO/weighted average costing.  By default FIFO or timestamp-based matching is simpler.  The system matches *sell* transactions to earlier *buys* of that token to compute realized gain.  Unmatched buys form the remaining holding lots (for future sales). 

- **Reconciliation & Matching:**  A key algorithm identifies which purchase(s) correspond to a sale to determine cost basis.  For example, using FIFO: when a user sells 1 BTC, match it to the oldest 1 BTC bought.  The matched lot’s cost is subtracted from sale proceeds to get gain.  Any leftover partial lots are updated.  Complex matching may be needed when multiple wallets or exchanges are involved; unique IDs and timestamps aid this.

- **Process Flow:**  A typical end-to-end flow is:  
   ① **Data Ingestion:** Fetch raw transaction CSVs or API data from exchanges and wallet blockchains.  ② **Data Parsing:** Classify each entry (buy, sell, deposit, etc.) and map to the system model.  ③ **Normalization:** Convert all values to INR and standardized token names.  ④ **Event Processing:** For each transaction: update wallet balances, record TDS (1% of sell amount) withheld by exchange, and flag taxable events.  ⑤ **Gain/Loss Calculation:** Use matching rules to compute gain/loss for each taxable sale.  ⑥ **Tax Computation:** Apply 30% tax to gains (plus applicable surcharge and cess). ⑦ **Reporting:** Generate reports (quarterly or annual) showing taxable VDA gains, TDS credits, and fillable ITR data (Schedule VDA).  

   ```mermaid
   flowchart LR
     A[Import Transactions] --> B{Determine Tx Type}
     B --> |"Buy/Sell"| C[Match Buys and Sells (FIFO)]; 
     B --> |"Airdrop/Reward"| D[Record Income Event];
     B --> |"Transfer/Swap"| E[Treat as Sale+Purchase];
     C --> F[Compute Gain/Loss on Sales];
     D --> F;
     E --> F;
     F --> G[Apply 30% Tax on Gains];
     G --> H[Generate Tax Report/Forms];
     H --> I[Deposit Tax; File Return];
   ```

- **Sample Calculation:**  *Example:* User buys 1 ETH at ₹150,000 and later sells it for ₹200,000.  Gain = ₹50,000; tax = ₹15,000 (30%).  TDS of 1% on ₹200,000 (₹2,000) is withheld by the buyer and can be credited.  If airdropped 100 ALGO coins worth ₹1,000 each, recording an `AIRDDROP` event yields ₹100,000 income (taxable as other income or as VDA sale later).  

- **APIs & Data Sources:**  Use official and reputable data feeds.  Price data: coinmarketcap.com, coingecko.com, or exchange APIs for historical rates.  Blockchain data: node providers (Infura, Alchemy) or blockchain explorers (Etherscan API, BscScan) for transaction details.  Exchange data: APIs or CSV export from Indian exchanges (e.g. WazirX, CoinDCX, ZebPay, etc.) for spot trades and user KYC info.  Government sources: income-tax e‑filing portal (for tax forms), CBDT/IT authorities (for updates).  International: OECD CARF details, global tax compliance frameworks.  

## 6. Risk Areas and Open Issues

- **Enforcement Risk:**  Crypto’s pseudonymous nature poses tax-evasion risk.  Recent laws (FIU scrutiny, CARF) aim to close gaps【64†L106-L115】【65†L1-L4】.  However, offshore trading via unregistered exchanges or decentralized platforms remains hard to monitor.  

- **Valuation and Data Integrity:**  Crypto volatility and multiple exchanges can complicate accurate valuations.  Price discrepancies or missing historical rates can lead to errors.  The system must handle inconsistent timestamps and multiple blockchains.  

- **Regulatory Uncertainties:**  – **GST treatment** remains unsettled: is crypto a “good” or “service”?  – **Novel tokens** (DeFi derivatives, ERC-20 rewards, governance tokens) lack clear classification.  – **Fiat vs Crypto Payments:**  If NFT/crypto is bought with stablecoins or foreign fiat, currency fluctuations and FEMA may trigger additional tax or compliance.  – **Indexation:**  With only 30% flat tax, no indexation is allowed.  Laws may change to introduce indexation or long-term vs short-term distinction in future.  

- **Legal Questions:**  – Are ICO tokens treated any differently?  – Treatment of crypto gifts vs sale (Section 56 gift taxation for large value gifts).  – How to tax self‑mining (PoW) or pooled mining payouts (likely business income).  – Territorial issues: If a foreign resident sells crypto to an Indian, is TDS 194S triggered?  – Applicability of DTAA benefits on NFTs/crypto is not clarified.  

- **Compliance Pressure:**  The emerging reporting regimes (Section 285BAA and CARF) create dual compliance burdens on exchanges【65†L7-L10】【64†L106-L115】.  Ensuring consistency between domestic AML filings and international disclosures is a challenge.  Non-compliance can lead to blocking of platforms or penalties.  

## 7. Implementation Checklist and Tables

**Key Implementation Steps:**  
1. **Statutory Review:** Catalog all relevant laws (Sections 2(47A), 115BBH, 194S, 285BAA, PMLA rules, etc.) and CBDT/CBIC notifications. Ensure the system’s logic reflects current provisions.  
2. **Data Acquisition:** Integrate APIs for exchanges and blockchain explorers. Schedule regular data pulls for transactions and prices.  
3. **Data Model:** Implement database schema as above (Wallet, Token, Transaction, User). Ensure each transaction record captures required fields (see Table below).  
4. **KYC/Registration:** Build user onboarding with PAN, Aadhaar verification. Prepare FIU registration (if operating as exchange).  
5. **Transaction Classification:** Develop rules to classify events (buys, sells, transfers, airdrops, etc.).  
6. **Valuation Module:** Incorporate a pricing engine to convert crypto amounts to INR at time of transaction. Allow choice of spot or VWAP.  
7. **Matching & Calculation:** Implement cost-basis matching (FIFO/LIFO) and gain computation for each sale.  
8. **TDS Handling:** On each taxable sale, calculate 1% TDS and simulate deposit (for reconciliation).  
9. **Reporting:** Generate summary of taxable gains and TDS credits. Populate ITR schedules (in CSV or e‑file format) for clients.  
10. **Audit Trails & Archival:** Ensure logging of all computations. Retain user and transaction records for the statutory retention period.  
11. **Compliance Updates:** Monitor legal changes (e.g. Budget announcements) and update logic (e.g. new tax slabs, treaties, CARF details).  

**Table: Required Data Fields for Crypto Tax System**

| **Entity**        | **Field**                  | **Description**                                  |
|-------------------|----------------------------|--------------------------------------------------|
| Wallet            | wallet_id                  | Unique ID                                       |
|                   | user_id (FK)               | Owner (via KYC/PAN)                              |
|                   | chain_id                   | Blockchain/network (e.g. Ethereum, BSC)         |
|                   | address                    | Wallet public address                           |
| Token             | token_id                   | Unique token ID                                 |
|                   | symbol                     | e.g. BTC, ETH                                   |
|                   | contract_address           | For ERC-20/721 tokens                            |
|                   | chain_id                   | Network (to identify main coin vs token)       |
|                   | decimals                   | Token precision                                 |
| Transaction       | tx_id                      | Unique transaction record ID                    |
|                   | wallet_id (FK)             | Initiating wallet (seller)                     |
|                   | counterparty_address       | Receiver wallet/address                        |
|                   | token_id (FK)              | Which token/coin moved                          |
|                   | amount                     | Quantity transferred                            |
|                   | timestamp                  | Date & time of transaction                      |
|                   | fiat_value                 | INR-equivalent value of `amount` at time        |
|                   | tx_type                    | Classification (BUY, SELL, AIRDROP, STAKE, etc.)|
|                   | tx_hash                    | Blockchain transaction hash (if on-chain)      |
|                   | fee_amount                 | Fee paid (in token units)                       |
|                   | fee_fiat_value             | INR value of fee at time                        |
|                   | tds_deducted               | INR amount of TDS (1%) withheld                 |

**Table: Tax Treatment Comparison**

| **Income/Transaction**              | **Tax Section/Head**          | **Rate**     | **Deductible**                   | **Loss offset?**    | **TDS/TCS**                    |
|------------------------------------|-------------------------------|--------------|---------------------------------|--------------------|-------------------------------|
| Sale of crypto coin (VDA transfer) | Sec 115BBH (Cap Gains)        | 30% + cess   | Only cost of acquisition         | No (Section 115BBH) | 1% TDS on payer (Sec 194S)    |
| Sale of NFT (VDA transfer)         | Sec 115BBH (Cap Gains)        | 30% + cess   | Only cost of acquisition         | No                 | 1% TDS                        |
| Mining/Staking rewards             | Business/Other income         | Slab rates   | Allowed (e.g. electricity)       | Yes (normal rules) | Possibly no (if paid to resident) |
| Crypto received as gift            | Sec 56(2)(x)/Business         | Exempt up to ₹50k; above taxed | N/A                | N/A               | N/A                           |
| Crypto airdrop/fork                | Business/Other income         | Slab rates   | N/A (treated as income)          | Yes (normal)       | N/A                           |
| Crypto-to-crypto swap              | Two transfers (Seller/Buyer)  | 30% on gains | Only cost basis                 | No (for both legs) | 1% TDS on value              |
| Crypto used to purchase goods      | Sale (cap gain) + GST?        | 30% on gain; GST unclear        | cost basis only    | No                 | GST may apply on merchant side|
| NFT Royalty (paid to creator)      | Other income/business         | Slab rates (e.g. 30% inc slab)   | If royalty (50% deduction) | Yes (normal) | 5% TDS if royalty (Sec 194J)  |
| Crypto loan interest earned        | Other income (Interest)       | Slab rates   | Interest expense                | Yes               | TDS 10% if >₹40k (Sec 194A)  |
| Crypto gifts to NRI (if any)       | Sec 56/183A (immovable props)*| N/A          | N/A                             | N/A               | N/A                           |

_*Note: If crypto is treated as immovable property (unlikely), special rules apply._ 

**Checklist for Implementation (Priority):**  
- ✅ Incorporate latest statutory updates (115BBH, 194S, CBIC/CBDT notifications).  
- ✅ Build KYC/AML onboarding for all users.  
- ✅ Integrate price feeds (INR-based) and exchange data.  
- ✅ Design database per data model above; ensure scalability for multiple chains.  
- ✅ Code classification logic (buys/sells, DeFi events).  
- ✅ Implement matching algorithm for cost basis (FIFO default).  
- ✅ Automate TDS accounting and ITR Schedule VDA generation.  
- ✅ Prepare audit logs and reports for regulators (PMLA/IT).  
- ✅ Monitor regulatory changes (e.g. new PMLA rules, CARF/CBC updates).  

