# When to mock

Mock at **system boundaries** only:

- External APIs (payment, email, and so on)
- Databases, when a real test database is impractical
- Time and randomness
- The file system, when a temporary directory is impractical

Everything you own (your modules, classes, and internal collaborators) runs for real in the test.

## Designing for mockability

At system boundaries, design interfaces that are easy to mock.

**1. Inject dependencies**

Pass external dependencies in rather than creating them internally:

```typescript
// Easy to mock
function processPayment(order, paymentClient) {
  return paymentClient.charge(order.total);
}

// Hard to mock
function processPayment(order) {
  const client = new StripeClient(process.env.STRIPE_KEY);
  return client.charge(order.total);
}
```

**2. Prefer SDK-style interfaces over generic fetchers**

Create one function per external operation instead of one generic function with conditional logic:

```typescript
// GOOD: each function is independently mockable
const api = {
  getUser: (id) => fetch(`/users/${id}`),
  getOrders: (userId) => fetch(`/users/${userId}/orders`),
  createOrder: (data) => fetch("/orders", { method: "POST", body: data }),
};

// BAD: mocking requires conditional logic inside the mock
const api = {
  fetch: (endpoint, options) => fetch(endpoint, options),
};
```

The SDK style means:

- Each mock returns one specific shape
- Test setup has no conditional logic
- It is easy to see which endpoints a test exercises
- Each endpoint keeps its own types
