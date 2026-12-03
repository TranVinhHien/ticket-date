# Ticket-Date — End-to-End Application Demo

This walkthrough demonstrates the complete user journey on **Ticket-Date** (`http://localhost:4200/`), from browsing events and reserving tickets to completing payment via **SePay VietQR** and verifying the confirmed ticket.

---

## 1. Home Page — Event Discovery (`/`)

Users browse published events with search, filtering, and real-time availability.

![Home Page - Event Discovery](./images/01-home.png)

---

## 2. Event Detail & Ticket Selection (`/events/:slug`)

Selecting an event (e.g., **HOZO International Music Festival 2026**) displays schedule, venue details, and ticket tiers with live inventory and pricing.

![Event Detail Page](./images/02-event-detail.png)

---

## 3. User Authentication (`/login`)

Unauthenticated users are prompted to sign in before proceeding to checkout.

![Login Page](./images/03-login.png)

---

## 4. Checkout Confirmation (`/checkout`)

Users review selected ticket tiers, quantities, and total amount calculated server-side before submitting the order.

![Checkout Summary Page](./images/04-checkout.png)

---

## 5. Order Processing & 5-Second Auto-Redirect

Once submitted, `order-service` deducts Redis stock atomically, persists the order in `PENDING` state with a transactional outbox event, and automatically redirects to the order detail page after **5 seconds**.

![Order Processing Screen](./images/05-order-processing.png)

---

## 6. Inventory Hold & SePay VietQR Payment (`/my-tickets/:orderId`)

- While the order is `PENDING`, the UI automatically polls every **5 seconds** until `inventory-service` completes the PostgreSQL stock hold and transitions the order to `RESERVED`.
- In the `RESERVED` state, the user initiates a **SePay** transaction and receives a dynamic **VietQR** code, exact amount (`350,000 VND`), and transfer reference (`TD7OE4P19R`).

![SePay VietQR Payment Screen](./images/06-sepay-payment.png)

---

## 7. Real-Time Payment Confirmation (`PAID`)

Upon receiving the SePay webhook (verified via HMAC-SHA256), `payment-service` atomically marks the transaction `SUCCESS` and publishes `PaymentSucceeded` to Kafka. `order-service` transitions the order to **`PAID`**, and the UI updates in real time.

![Paid Order Detail Page](./images/07-order-paid.png)

---

## 8. My Tickets History (`/my-tickets`)

Users can view all past and active orders along with their current fulfillment status.

![My Tickets List Page](./images/08-my-tickets.png)

---

## Demo Session Summary

| Field | Value |
| :--- | :--- |
| **Order ID** | `7dda95ba-10ee-4575-99bc-bc2db50b5d96` |
| **Order Code** | `ORD-20261203143343-B98038FE` |
| **Transaction ID** | `849fce2d-fd71-43e9-aa8a-650f4f5f4a55` |
| **Transfer Code** | `TD7OE4P19R` |
| **Amount** | `350,000 VND` |
| **Final Status** | `PAID` |
