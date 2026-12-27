# Purpose

BikeUp helps a rider keep a bike in service without maintaining a spreadsheet by hand.

The current workflow lives in the [Bike Maintenance spreadsheet](https://docs.google.com/spreadsheets/d/10iwAlMQwusCk2-C0lolXZvemoyC2UtLDUn2pcwnkRAc/edit?usp=sharing). That sheet tracks one bike: a component catalog with mileage intervals, a log of services, the current odometer, items that are overdue, and items coming up. BikeUp keeps that model and makes it usable for many riders and many bikes.

## Who it is for

- A rider who owns one or more bikes and wants to know what service is due.
- A rider who already tracks wear items such as chain wax, tires, brake pads, and bar tape by mileage.
- A rider who wants the same information on a phone in the garage and on a desktop browser.

BikeUp is a personal maintenance log. It is not a shop management system, a social feed, or a ride recorder.

## Spreadsheet workflows it replaces

| Spreadsheet habit | BikeUp equivalent |
| --- | --- |
| Keep a Components tab of name + service frequency in miles | Per-user recommended maintenance catalog |
| Append a row when a component is serviced, with mileage | `PerformMaintenance` on a bike |
| Type the current odometer into a cell | `UpdateMileage` |
| Formula: next service = last service miles + frequency | Derived on read from history and catalog |
| Pivot of components where current miles >= next service | Due and overdue items on the bike |
| Pivot of latest service per component, ordered by next service | Upcoming maintenance for a bike |
| One sheet for one bike | Many bikes per account |

Sample catalog intervals from the sheet:

| Component | Service frequency (miles) |
| --- | --- |
| Front tire | 4,000 |
| Rear tire | 2,500 |
| Front rim | 30,000 |
| Rear rim | 30,000 |
| Front disk | 8,000 |
| Rear disk | 8,000 |
| Chain | 2,000 |
| Rear cassette | 10,000 |
| Front cassette | 10,000 |
| Chain wax | 400 |
| Front brake pad | 2,000 |
| Rear brake pad | 1,500 |
| Bar tape | 2,000 |

The sheet labels the rear rotor as `Rear risk`. BikeUp treats that as `Rear disk`.

## In scope

- Account creation with email and password.
- Login with email and password.
- Login with Google.
- View the signed-in account email, creation date, and unit preference.
- Bearer-token identity on authenticated API calls.
- Create a bike with name, brand, and current miles.
- Update a bike's name and brand / model.
- Update a bike's mileage.
- Record maintenance on a bike component, with an optional date.
- List maintenance history for a bike.
- List the signed-in user's bikes.
- Create or update a recommended maintenance interval for a component.
- List the user's recommended maintenance catalog.
- List upcoming maintenance for a bike, including due and overdue amounts.
- Persist all of the above in PostgreSQL.
- Serve a responsive React UI that works in a desktop browser and on a phone.
- Provide upgrade and downgrade database migrations.
- Keep an ERD in the repository, generated from schema once implementation starts.

## Out of scope for the first product

- Ride recording, GPS, or Strava activity import.
- Shop booking, parts inventory, or payments.
- Sharing bikes or maintenance history with other users.
- Time-based intervals (weeks or months). The spreadsheet model is mileage-only.
- Per-bike override of catalog frequencies. The catalog is per user and applies to each of that user's bikes.
- Native mobile apps. The web UI is responsive.

## Product rules

1. The API, database, and maintenance math always use miles. The web UI can display and accept kilometers, then convert to miles before each request.
2. A recommended interval belongs to the user, not to a single bike.
3. Upcoming and overdue values are computed. They are not stored as source data.
4. The latest maintenance event for a component on a bike is the one with the greatest service mileage. If mileages tie, the later `performed_at` (or later created timestamp) wins.
5. A component is due when `current_miles >= next_service_miles`.
6. Amount overdue is `max(0, current_miles - next_service_miles)`.
7. Authenticated operations always act as the user identified by the bearer token. A rider can only see and change their own bikes and catalog.
