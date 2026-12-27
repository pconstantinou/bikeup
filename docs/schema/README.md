# Generated schema ERD

Generated from the live PostgreSQL schema.

```mermaid
erDiagram
  users ||--o{ bikes : owner_id
  users ||--o{ recommended_maintenance : owner_id
  bikes ||--o{ maintenance_events : bike_id
  recommended_maintenance ||--o{ maintenance_events : component_id
  bikes {
    uuid id
    uuid owner_id
    text name
    text brand
    numeric current_miles
    timestamp with time zone created_at
    timestamp with time zone updated_at
  }
  maintenance_events {
    uuid id
    uuid bike_id
    uuid component_id
    numeric miles
    date performed_at
    timestamp with time zone created_at
  }
  recommended_maintenance {
    uuid id
    uuid owner_id
    text component
    numeric miles_frequency
    timestamp with time zone created_at
    timestamp with time zone updated_at
  }
  schema_migrations {
    bigint version
    boolean dirty
  }
  users {
    uuid id
    text email
    text password_hash
    text google_sub
    timestamp with time zone created_at
    timestamp with time zone updated_at
  }
```
