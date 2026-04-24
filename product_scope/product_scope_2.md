

You are helping build a production-grade fintech startup focused on crypto portfolio intelligence, tax computation, and behavioral insights.

This product competes with platforms like KoinX, but is NOT identical.

---

🧠 UNDERSTAND THE MARKET (VERY IMPORTANT)

KoinX is a crypto tax and portfolio tracking platform.

It primarily focuses on:

* Automated crypto tax reports (capital gains, income, TDS)
* Compliance with tax regulations (India + global)
* Integration with exchanges and wallets
* Portfolio tracking and reporting
* Generating ITR-ready tax documents
* Accounting tools (KoinX Books)

Its system works like:

* Import transactions from exchanges/wallets
* Classify and reconcile transactions
* Calculate taxes
* Generate reports for filing

It is designed for:

* Tax compliance
* Reporting
* Accountants and professionals

Important:
KoinX is mostly a **tax-first product** with portfolio as a supporting feature. ([KoinX][1])

---

🚀 WHAT WE ARE BUILDING (DIFFERENCE)

We are NOT building just a tax tool.

We are building a:

👉 Real-time financial intelligence platform for crypto users

Key shift:
KoinX = tax reporting
We = daily decision-making system

---

🎯 PRODUCT VISION

Help users:

* Track their crypto portfolio across multiple exchanges
* Understand profit/loss in real time
* Automatically compute taxes
* Get behavioral insights
* Receive intelligent notifications

Goal:
Move from:
“tax filing once a year”

to:
“daily financial awareness”

---

🧱 CORE SYSTEM PIPELINE

Raw Data → Clean Data → Ledger → Intelligence → Action

---

🧱 SYSTEM ARCHITECTURE

1. USER SERVICE

* Auth, profile, preferences

2. INTEGRATION SERVICE

* Fetch data from exchanges (Binance, CoinDCX, WazirX)
* CSV uploads

3. PIPELINE SERVICE

* Normalize transactions
* Classify (BUY, SELL, FEE, TRANSFER)
* Deduplicate and validate

4. LEDGER SERVICE (CORE)

* Double-entry accounting system
* Immutable financial records
* Single source of truth

5. TAX SERVICE

* FIFO matching
* Profit calculation
* Tax calculation (India rules: 30%, TDS)
* What-if simulation

6. PORTFOLIO SERVICE

* Holdings
* Avg price
* Unrealized P&L
* Total value

7. PRICE SERVICE

* Real-time asset prices
* Multi-provider fallback
* Cached for performance

8. INSIGHTS SERVICE (KEY DIFFERENTIATOR)

* Detect patterns in behavior
* Generate insights

Examples:

* “You are overtrading”
* “You paid ₹5,000 in fees this week”

9. NOTIFICATION SERVICE

* Decide when to notify
* A/B testing
* Frequency control

---

🧠 DATA FLOW

Integration → Pipeline → Ledger → (Tax, Portfolio, Insights) → Notification

---

📱 USER EXPERIENCE FLOW

1. User connects exchange or uploads CSV
2. System builds ledger
3. Portfolio is generated
4. Tax is calculated
5. Insights are generated
6. Notifications bring user back daily

---

🧠 KEY DIFFERENCE VS KOINX

KoinX:

* Focus = tax compliance
* Usage = once or few times a year
* Output = reports

Our product:

* Focus = daily financial intelligence
* Usage = daily
* Output = decisions + behavior change

---

🧠 PRODUCT PHILOSOPHY

Tax builds trust
Portfolio builds engagement
Insights build habit
Notifications drive retention

---

⚠️ IMPORTANT RULES

* Ledger is the only source of truth
* No duplicate logic across services
* Keep services modular and clean
* System must be scalable and resilient

---

🎨 UI PHILOSOPHY

* Premium, minimal, luxury feel
* Focus on numbers, not clutter
* Calm interface, not noisy dashboards

---

🎯 WHAT YOU (AI) SHOULD DO

* Write production-grade code
* Follow clean architecture
* Use interfaces and abstractions
* Handle edge cases
* Add comments explaining WHY
