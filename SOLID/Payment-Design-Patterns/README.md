# Payment Design Patterns (Go)

Each pattern is in its own folder. Run any one with:

```
go run Payment-Design-Patterns/Behavioural/Strategy/main.go
```

| Pattern | One line | Payment example |
|---|---|---|
| **Creational** — how objects are created | | |
| Singleton | Only one object in the whole app | One shared PaymentGateway client |
| Factory | A function picks which object to create | `NewPayment("upi")` returns UPI payment |
| Abstract Factory | Creates a family of related objects | Stripe gives Payment + Refund together |
| Builder | Build a big object step by step | PaymentRequest with optional fields |
| Prototype | Create by copying an existing object | Clone merchant settings loaded once from DB (deep copy) |
| **Structural** — how objects are connected | | |
| Adapter | Convert one interface to another | Wrap PayPal SDK to match our interface |
| Decorator | Add features by wrapping | Logging + fraud check around payment |
| Facade | One simple method hides many steps | `checkout.PlaceOrder()` |
| Proxy | Middle man that controls access | Auth + rate limit before bank service |
| Composite | Treat one and group the same way | Split restaurant bill (groups inside groups) with rollback |
| Bridge | Separate two dimensions that vary | Payment type × Gateway |
| **Behavioural** — how objects talk | | |
| Strategy | Pick an algorithm at runtime | Switch UPI / Card / Wallet |
| Observer | Notify all subscribers on change | Email, SMS, Invoice on payment success |
| Command | Request as an object (queue/retry/log) | Charge / Refund queue with retry + audit log |
| Chain of Responsibility | Pass request through handlers | Validate → balance → fraud → pay |
| State | Behaviour depends on current state | Created → Paid → Refunded |
| Template Method | Fixed steps, some steps vary | validate → charge → receipt |

## Money in these examples

Amounts are `int64` in **paise** (1 rupee = 100 paise), never `float64`.
Floats can't store values like 0.1 exactly, so money math slowly goes wrong.
Go allows `_` in numbers, so `500_00` reads as ₹500.00.

## Commonly confused pairs

- **Factory vs Abstract Factory** — one object vs a family of objects.
- **Strategy vs State** — Strategy: the *caller* chooses the algorithm. State: the object *changes itself* as its state changes.
- **Decorator vs Proxy** — Decorator adds features; Proxy controls access.
- **Adapter vs Facade** — Adapter makes one interface fit another; Facade simplifies many classes into one call.
