import hashlib
import json
import os
import random
import subprocess
import uuid
from datetime import datetime, timedelta


def _seed_dev_password() -> str:
    """Plain dev password for seeded users (override with SEED_DEV_PASSWORD)."""
    return os.environ.get("SEED_DEV_PASSWORD", "DevSeed123!")


def _bcrypt_hash_via_go(password: str) -> str:
    """Hash password using services/user-service/cmd/genhash (needs Go)."""
    repo_root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    user_svc = os.path.join(repo_root, "services", "user-service")
    env = os.environ.copy()
    env["SEED_DEV_PASSWORD"] = password
    try:
        proc = subprocess.run(
            ["go", "run", "./cmd/genhash"],
            cwd=user_svc,
            capture_output=True,
            text=True,
            env=env,
            check=False,
            timeout=120,
        )
    except FileNotFoundError as exc:
        raise RuntimeError(
            "Go is required to bcrypt the seed password "
            "(run from repo root with Go on PATH)."
        ) from exc
    if proc.returncode != 0:
        err = (proc.stderr or proc.stdout or "").strip()
        raise RuntimeError(f"go run ./cmd/genhash failed: {err}")
    line = proc.stdout.strip().splitlines()
    digest = line[-1].strip() if line else ""
    if not digest.startswith("$2"):
        raise RuntimeError(f"unexpected genhash output: {proc.stdout!r}")
    return digest


def generate_data():
    assets = ["BTC", "ETH", "AAPL", "TSLA", "GOLD", "INR_INDEX"]
    users = []

    # Deterministic seed for reproducibility
    random.seed(42)

    # Pre-calculate how many trades each user has
    user_trade_counts = [random.randint(1, 10) for _ in range(1000)]
    total_trades_needed = sum(user_trade_counts)

    # Create a list of trade types to ensure exact distribution
    # 40% profit, 40% loss, 20% zero/mixed
    num_profit = int(total_trades_needed * 0.40)
    num_loss = int(total_trades_needed * 0.40)
    num_mixed = total_trades_needed - num_profit - num_loss

    trade_types = (['profit'] * num_profit) + (['loss'] * num_loss) + (['mixed'] * num_mixed)
    random.shuffle(trade_types)

    trade_type_iter = iter(trade_types)

    dev_pw = _seed_dev_password()
    password_hash = _bcrypt_hash_via_go(dev_pw)

    # SQL generation
    sql_lines = []
    sql_lines.append("-- Seed data for 1000 users and their trades")
    sql_lines.append(
        "-- Dev login (all seeded users share this password): "
        "user1@example.com / "
        + dev_pw
    )
    sql_lines.append("BEGIN;")

    for u_idx in range(1, 1001):
        user_id_str = str(u_idx)
        email = f"user{u_idx}@example.com"
        display_name = f"User {u_idx}"
        created_at = datetime(2025, 1, 1).isoformat() + "Z"

        sql_lines.append(f"INSERT INTO users (id, email, display_name, password_hash, created_at, updated_at) VALUES ({u_idx}, '{email}', '{display_name}', '{password_hash}', '{created_at}', '{created_at}') ON CONFLICT (id) DO NOTHING;")

        num_trades = user_trade_counts[u_idx-1]
        trades = []

        user_total_profit = 0
        user_taxable_profit = 0

        user_holdings = {}

        for t_idx in range(1, num_trades + 1):
            trade_id = f"T{u_idx}-{t_idx}"
            asset = assets[(u_idx + t_idx) % len(assets)]

            quantity = round(random.uniform(0.1, 50), 4)
            if random.random() < 0.1:
                quantity = round(random.uniform(0.1, 0.5), 4)

            buy_price = round(random.uniform(10, 10000), 2)

            t_type = next(trade_type_iter)
            if t_type == 'profit':
                sell_price = round(buy_price * random.uniform(1.05, 1.5), 2)
                if sell_price <= buy_price:
                    sell_price = buy_price + 1.0
                if random.random() < 0.1:
                    sell_price = round(buy_price * random.uniform(2, 5), 2)
            elif t_type == 'loss':
                sell_price = round(buy_price * random.uniform(0.5, 0.95), 2)
                if sell_price >= buy_price:
                    sell_price = buy_price - 1.0
            else: # Mixed/Zero
                sell_price = buy_price

            sell_price = round(sell_price, 2)

            # Timestamps
            start_date = datetime(2025, 1, 1)
            buy_ts_dt = start_date + timedelta(days=random.randint(0, 700), seconds=random.randint(0, 86400))
            sell_ts_dt = buy_ts_dt + timedelta(days=random.randint(1, 30), seconds=random.randint(0, 86400))

            buy_ts = buy_ts_dt.isoformat() + "Z"
            sell_ts = sell_ts_dt.isoformat() + "Z"

            trade_profit = round((sell_price - buy_price) * quantity, 2)
            user_total_profit += trade_profit
            if trade_profit > 0:
                user_taxable_profit += trade_profit

            trades.append({
                "trade_id": trade_id,
                "asset": asset,
                "buy_price": buy_price,
                "sell_price": sell_price,
                "quantity": quantity,
                "buy_timestamp": buy_ts,
                "sell_timestamp": sell_ts,
                "notes": ""
            })

            # UUIDs
            buy_uuid = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"BUY-{trade_id}"))
            sell_uuid = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"SELL-{trade_id}"))
            group_id = f"G-{trade_id}"

            # 1. ledger_entries
            sql_lines.append(f"INSERT INTO ledger_entries (id, user_id, entry_type, asset, amount, value_in_inr, reference_id, group_id, occurred_at, created_at) VALUES ('{buy_uuid}', '{user_id_str}', 'BUY', '{asset}', {quantity}, {buy_price * quantity}, 'REF-BUY-{trade_id}', '{group_id}', '{buy_ts}', '{buy_ts}') ON CONFLICT (id) DO NOTHING;")
            sql_lines.append(f"INSERT INTO ledger_entries (id, user_id, entry_type, asset, amount, value_in_inr, reference_id, group_id, occurred_at, created_at) VALUES ('{sell_uuid}', '{user_id_str}', 'SELL', '{asset}', {quantity}, {sell_price * quantity}, 'REF-SELL-{trade_id}', '{group_id}', '{sell_ts}', '{sell_ts}') ON CONFLICT (id) DO NOTHING;")

            # 2. realized_gains
            rg_uuid = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"RG-{trade_id}"))
            proceeds = round(sell_price * quantity, 2)
            cost = round(buy_price * quantity, 2)
            profit = round(trade_profit, 2)
            sql_lines.append(f"INSERT INTO realized_gains (id, user_id, asset, sell_entry_id, buy_entry_id, matched_qty, proceeds_paise, cost_paise, fee_paise, profit_paise, sell_occurred_at, buy_occurred_at, tax_paise, tds_paise, created_at) VALUES ('{rg_uuid}', '{user_id_str}', '{asset}', '{sell_uuid}', '{buy_uuid}', {quantity}, {int(proceeds*100)}, {int(cost*100)}, 0, {int(profit*100)}, '{sell_ts}', '{buy_ts}', {int(max(0, profit*100)*0.1)}, 0, '{sell_ts}') ON CONFLICT (id) DO NOTHING;")

            # 3. pipeline_processed_transactions
            buy_hash = hashlib.sha256(f"REF-BUY-{trade_id}".encode()).hexdigest()
            sell_hash = hashlib.sha256(f"REF-SELL-{trade_id}".encode()).hexdigest()
            sql_lines.append(f"INSERT INTO pipeline_processed_transactions (reference_id, user_id, source, processed_at, payload_hash) VALUES ('REF-BUY-{trade_id}', '{user_id_str}', 'MANUAL', '{buy_ts}', '{buy_hash}') ON CONFLICT (reference_id) DO NOTHING;")
            sql_lines.append(f"INSERT INTO pipeline_processed_transactions (reference_id, user_id, source, processed_at, payload_hash) VALUES ('REF-SELL-{trade_id}', '{user_id_str}', 'MANUAL', '{sell_ts}', '{sell_hash}') ON CONFLICT (reference_id) DO NOTHING;")

        # 4. tax_open_lots and portfolio_holdings
        ol_trade_id = f"T{u_idx}-OPEN"
        ol_asset = assets[u_idx % len(assets)]
        ol_qty = round(random.uniform(1, 10), 4)
        ol_buy_price = round(random.uniform(100, 5000), 2)
        ol_buy_ts = (datetime(2025, 1, 1) + timedelta(days=random.randint(0, 365))).isoformat() + "Z"
        ol_uuid = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"OL-{ol_trade_id}"))
        ol_buy_uuid = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"BUY-{ol_trade_id}"))
        sql_lines.append(f"INSERT INTO ledger_entries (id, user_id, entry_type, asset, amount, value_in_inr, reference_id, group_id, occurred_at, created_at) VALUES ('{ol_buy_uuid}', '{user_id_str}', 'BUY', '{ol_asset}', {ol_qty}, {ol_buy_price * ol_qty}, 'REF-BUY-{ol_trade_id}', 'G-{ol_trade_id}', '{ol_buy_ts}', '{ol_buy_ts}') ON CONFLICT (id) DO NOTHING;")
        sql_lines.append(f"INSERT INTO tax_open_lots (id, user_id, asset, buy_entry_id, buy_occurred_at, qty_remaining, cost_remaining_paise, created_at, updated_at) VALUES ('{ol_uuid}', '{user_id_str}', '{ol_asset}', '{ol_buy_uuid}', '{ol_buy_ts}', {ol_qty}, {int(ol_buy_price * ol_qty * 100)}, '{ol_buy_ts}', '{ol_buy_ts}') ON CONFLICT (id) DO NOTHING;")

        # Portfolio holdings for the open lot
        hold_uuid = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"HOLD-{u_idx}-{ol_asset}"))
        sql_lines.append(f"INSERT INTO portfolio_holdings (id, user_id, asset, quantity, total_cost_basis_paise, avg_cost_paise_per_unit, updated_at) VALUES ('{hold_uuid}', '{user_id_str}', '{ol_asset}', {ol_qty}, {int(ol_buy_price * ol_qty * 100)}, {ol_buy_price * 100}, '{ol_buy_ts}') ON CONFLICT (id) DO NOTHING;")

        # 5. tax_summary
        expected_tax = round(user_taxable_profit * 0.10, 2)
        summary_uuid = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"SUM-{u_idx}"))
        sql_lines.append(f"INSERT INTO tax_summary (id, user_id, period_type, period_start, total_proceeds_paise, total_profit_paise, total_tax_paise, total_tds_paise, updated_at) VALUES ('{summary_uuid}', '{user_id_str}', 'YEAR', '2025-04-01', 0, {int(user_taxable_profit*100)}, {int(expected_tax*100)}, 0, '{created_at}') ON CONFLICT (id) DO NOTHING;")

        # 6. tax_insights
        insight_uuid = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"INS-{u_idx}"))
        payload = json.dumps({"top_asset": assets[random.randint(0, 5)], "trade_count": num_trades})
        sql_lines.append(f"INSERT INTO tax_insights (id, user_id, insight_key, payload, created_at) VALUES ('{insight_uuid}', '{user_id_str}', 'TRADING_SUMMARY', '{payload}', '{created_at}') ON CONFLICT (id) DO NOTHING;")

        # 7. notifications
        notif_uuid = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"NOTIF-{u_idx}"))
        sql_lines.append(f"INSERT INTO notifications (id, user_id, title, body, type, status, created_at) VALUES ('{notif_uuid}', '{user_id_str}', 'Tax Computation Complete', 'Your tax summary for FY 2025 is ready.', 'TAX_UPDATE', 'sent', '{created_at}') ON CONFLICT (id) DO NOTHING;")

        # 8. portfolio_snapshots
        snap_uuid = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"SNAP-{u_idx}"))
        total_value = int(ol_buy_price * ol_qty * 100 * 1.1) # 10% unrealized gain for snapshot
        total_invested = int(ol_buy_price * ol_qty * 100)
        unrealized_pnl = total_value - total_invested
        sql_lines.append(f"INSERT INTO portfolio_snapshots (id, user_id, total_value_paise, total_invested_paise, total_unrealized_pnl_paise, prices, created_at) VALUES ('{snap_uuid}', '{user_id_str}', {total_value}, {total_invested}, {unrealized_pnl}, '{json.dumps({ol_asset: ol_buy_price*1.1})}', '{ol_buy_ts}') ON CONFLICT (id) DO NOTHING;")

        users.append({
            "user_id": user_id_str,
            "trades": trades,
            "total_profit": round(user_total_profit, 2),
            "taxable_profit": round(user_taxable_profit, 2),
            "expected_tax": expected_tax
        })

    sql_lines.append("COMMIT;")
    return users, sql_lines

if __name__ == "__main__":
    data, sql = generate_data()
    with open("test_trades_1000.json", "w") as f:
        json.dump(data, f, indent=2)
    with open("seed_data.sql", "w") as f:
        f.write("\n".join(sql))
    print("Generated 1000 users in test_trades_1000.json and seed_data.sql")
