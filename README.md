# Go-Routing: Standard Library Monster API

A lightweight Go REST API demonstrating advanced routing, middleware chaining, and sub-routing using only the `net/http` standard library.

## 🚀 Features
- **Zero Dependencies**: Built strictly with the Go standard library.
- **Middleware Stacks**: A custom implementation to chain global and route-specific middleware.
- **Sub-routing**: Uses `http.StripPrefix` for versioned API paths (`/v1/`).
- **Context-Aware**: Pass user authentication data securely through request contexts.