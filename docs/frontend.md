# Frontend

The BikeUp UI is a responsive React application. It should work in a desktop browser and on a phone. Visual language follows Strava: athletic, high-contrast, and focused on the current activity. BikeUp's "activity" is bike condition and upcoming service, not a GPS ride.

The browser does not call gRPC. React talks to Next.js routes. Next.js uses server-side gRPC clients to proxy those requests to the Go API. The BFF loads `proto/bikeup/v1/*.proto` plus the vendored `proto/buf/validate/validate.proto` annotations. See [architecture.md](architecture.md) and [api.md](api.md).

## Goals

- Sign up, log in, and log in with Google.
- See bikes, current miles, and what is due.
- Log mileage and record maintenance quickly on a phone.
- Edit the recommended catalog.
- Stay readable at phone width and at desktop width.
- Switch the UI between miles and kilometers.
- Open Account to see the profile, unit preference, and confirmed sign out.

## Visual language

Borrow Strava's product feel without copying trademarks or assets:

| Token | Direction |
| --- | --- |
| Accent | Strong orange for primary actions and due states |
| Background | Near-white pages, white cards, light gray dividers |
| Type | Clean sans-serif, large numeric miles, compact labels |
| Density | Phone: stacked cards. Desktop: list plus detail |
| Status | Due and overdue use the accent color. Upcoming uses neutral text |
| Navigation | Bottom tab bar on phone. Left or top nav on desktop |

Primary numbers are distance. The default unit is miles. Cards show component name, last service, next service, and remaining or overdue distance in the selected unit.

## Information architecture

```mermaid
flowchart TD
  Landing[Landing]
  Auth[LoginOrCreateAccount]
  Home[BikeList]
  Bike[BikeDetail]
  History[MaintenanceHistory]
  Log[LogMaintenance]
  Miles[UpdateMileage]
  Edit[EditBike]
  Catalog[RecommendedCatalog]
  Account[AccountSettings]

  Landing --> Auth
  Auth --> Home
  Home --> Bike
  Bike --> History
  Bike --> Log
  Bike --> Miles
  Bike --> Edit
  Home --> Catalog
  Home --> Account
```

## Screens

### Landing / auth

- Create account: email, password.
- Login: email, password.
- Login with Google.
- After success, store the BikeUp JWT in `localStorage` and go to the bike list.
- If the home page finds a valid stored token, it forwards the rider to the bike list.

### Bike list

Maps to `ListBikes`. Each card shows name, brand, current distance, and a due count from `ListUpcomingMaintenanceForBike`. Empty state: create the first bike.

### Create bike

Maps to `CreateBike`. Fields: name, brand / model, current distance. The UI converts kilometers to miles before the request.

### Bike detail

Shows current distance, due items, and upcoming items. Actions: update odometer, edit bike, log maintenance, open history.

Due section matches the spreadsheet Service Due view: component, last service, next service, amount overdue. Clicking a due or upcoming item asks for confirmation, then logs that component at the bike's current miles and today's date. After a due item is logged, it slides into its place on the upcoming list.

Upcoming section matches Future Service: latest service per component, ordered by next service miles.

### Update odometer

Maps to `UpdateMileage`. Numeric distance field, current value prefilled in the selected unit. The UI converts kilometers to miles before `PATCH`. Cancel returns to the bike page without saving.

### Edit bike

Maps to `UpdateBike`. Fields: name and brand / model, current values prefilled. Cancel returns to the bike page without saving.

### Log maintenance

Maps to `PerformMaintenance`. Fields: component (from the catalog), distance (default current bike odometer), optional date. The UI converts kilometers to miles before the request. Due and upcoming items on the bike page can also log the selected component at current miles and today's date after confirmation.

### Maintenance history

Maps to `ListMaintenanceHistory`. Reverse chronological log of component, distance, next service, and date. Values are shown in the selected unit. A back link returns to the bike page.

### Recommended catalog

Maps to `ListRecommendedMaintenance` and `RecommendedMaintenance`. List of component and interval. Tap a component to edit its interval. The form can also add a new component. Intervals are entered in the selected unit and stored as miles. Cancel leaves the current interval unchanged.

### Account

The Account tab opens this screen. It does not sign the rider out. The screen shows the email and account creation date from `GetAccount`, plus the miles/kilometers preference. The unit choice is stored in the browser. It is not sent to the API. Sign out asks for confirmation, then clears the local session.

## Responsive layout

| Viewport | Layout |
| --- | --- |
| Phone, &lt; 768px | Single column, bottom tabs: Bikes, Catalog, Account. Full-width cards. Sticky primary action. Account opens the profile, unit preference, and confirmed sign out. |
| Tablet and desktop, ≥ 768px | Top bar, bike list, and a wider detail pane. History as a table. |

Touch targets are at least 44px. Forms use native inputs. Distance fields use a decimal keypad on phones.

## Client state

- Session: BikeUp JWT and user profile in `localStorage` keys `bikeup.token` and `bikeup.user`. The session lasts until sign out or token expiry.
- Distance unit: `localStorage` key `bikeup.distanceUnit`, either `mi` or `km`. Default is `mi`.
- Server state: bikes, catalog, history, upcoming. Fetch through the BFF. Refetch after writes.
- No bike or catalog data is stored as the source of truth in the browser.
- Display conversion uses `1 mile = 1.609344 kilometers`. Requests still send miles.

Unauthenticated visits to app screens redirect to login. A 401 from the BFF clears the token and returns to login. A valid session on `/`, `/login`, or `/signup` goes to `/bikes`.

## BFF responsibilities

- Serve the React app.
- Translate JSON to gRPC.
- Forward `Authorization: Bearer <token>`.
- Map gRPC errors to HTTP.
- Keep the gRPC address and Google client configuration on the server.
- Write structured `pino` logs at `debug`, `info`, and `error`.
- Serve `/api/health` for load balancer and ECS probes. The route succeeds only when the gRPC API reports serving.

The BFF does not re-implement maintenance math. Upcoming and overdue values come from `ListUpcomingMaintenanceForBike`.

The BFF and API always speak miles. Kilometer conversion happens only in the React UI.

## Accessibility

- Color is not the only due indicator. Due rows also say "Due" or show amount overdue.
- Forms have labels.
- Contrast meets WCAG AA for text and orange-on-white actions.

## Related documents

- [purpose.md](purpose.md)
- [api.md](api.md)
- [spreadsheet-mapping.md](spreadsheet-mapping.md)
- [adr/0003-nextjs-bff.md](adr/0003-nextjs-bff.md)
