import json
import random
from datetime import datetime, timedelta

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

    for u_idx in range(1, 1001):
        user_id = f"U{u_idx}"
        num_trades = user_trade_counts[u_idx-1]
        trades = []

        user_total_profit = 0
        user_taxable_profit = 0

        for t_idx in range(1, num_trades + 1):
            trade_id = f"T{u_idx}-{t_idx}"
            asset = assets[(u_idx + t_idx) % len(assets)]

            quantity = round(random.uniform(0.1, 50), 4)
            # Edge case: very small fractional quantities (0.1-0.5)
            if random.random() < 0.1:
                quantity = round(random.uniform(0.1, 0.5), 4)

            buy_price = round(random.uniform(10, 10000), 2)

            t_type = next(trade_type_iter)
            if t_type == 'profit':
                # ensure profit even after rounding
                sell_price = round(buy_price * random.uniform(1.05, 1.5), 2)
                if sell_price <= buy_price:
                    sell_price = buy_price + 1.0
                # High profit edge case
                if random.random() < 0.1:
                    sell_price = round(buy_price * random.uniform(2, 5), 2)
            elif t_type == 'loss':
                sell_price = round(buy_price * random.uniform(0.5, 0.95), 2)
                if sell_price >= buy_price:
                    sell_price = buy_price - 1.0
            else: # Mixed/Zero
                if random.random() < 0.5:
                    sell_price = buy_price # Zero profit
                else:
                    # Mixed: very small gain or loss
                    # to make it "zero" or "mixed" it should be very close to buy price
                    # but if we want it to be exactly zero sometimes, we already have sell_price = buy_price
                    # Let's just use sell_price = buy_price for "zero profit" trades to meet the edge case
                    sell_price = buy_price

            sell_price = round(sell_price, 2)

            # Timestamps in 2025-2026
            start_date = datetime(2025, 1, 1)
            buy_ts = start_date + timedelta(days=random.randint(0, 700), seconds=random.randint(0, 86400))
            sell_ts = buy_ts + timedelta(days=random.randint(1, 30), seconds=random.randint(0, 86400))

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
                "buy_timestamp": buy_ts.isoformat() + "Z",
                "sell_timestamp": sell_ts.isoformat() + "Z",
                "notes": ""
            })

        expected_tax = round(user_taxable_profit * 0.10, 2)

        users.append({
            "user_id": user_id,
            "trades": trades,
            "total_profit": round(user_total_profit, 2),
            "taxable_profit": round(user_taxable_profit, 2),
            "expected_tax": expected_tax
        })

    return users

if __name__ == "__main__":
    data = generate_data()
    with open("test_trades_1000.json", "w") as f:
        json.dump(data, f, indent=2)
    print("Generated 1000 users in test_trades_1000.json")
