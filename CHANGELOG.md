# Changelog

All notable changes to this module are listed here. Versions follow [Semantic Versioning](https://semver.org).

## Unreleased

## 0.3.0 (2 December 2026)

### Added

- Add test funds to your Test balance (`POST /balance/test-funds`): `Balance.AddTestFunds(ctx)` returns a `*TestFundsResult`.

## 0.2.0 (29 November 2026)

### Added

- `Offers.Get(ctx, offerID)` reads one Offer by its id (`GET /offers/{offer_id}`), returning `*OfferDetails` with the same fields as an item of `Offers.List`. An Offer of another account or of the other mode gives a `*NotFoundError`.
- `Offers.Analytics` now returns `TimeZone`, `ByDay` (views and clicks for each day of the period) and `Demographics` (views and clicks by age group and gender). A hidden group's `Count` is `nil`.

### Changed

- The README follows the same layout as the other Agilis Advertising SDKs, with links to the developer hub, the SDKs page and the MCP server, and a Live mode section.
- Doc comments say that Live changes are paid from the balance of the person who owns the API key.

## 0.1.0 (23 November 2026)

### Added

- The client, with the API key from the caller or `AGILIS_API_KEY`, and options for the base URL, timeout, retries and HTTP client.
- Every operation of the Agilis Advertising REST API: categories, interests, Offers, Event categories, Event currencies, Event config, Events, webhook endpoints and webhook events.
- Auto-paging iterators for Offers, Events and webhook events.
- Idempotency keys for creating Offers and publishing Events, kept across retries.
- Retries with `Retry-After` and exponential backoff.
- Typed errors that work with `errors.As`.
- `ConstructEvent` and `VerifySignature` for webhook messages.
