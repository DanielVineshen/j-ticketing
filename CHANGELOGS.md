# Ticketing Changelogs
## June 12, 2026
### Migration to Postgres
- All db accesses in Go have been updated to support Postgres
- Note: manual data migration from MariaDB to Postgres is required. Below is the commands to migrate from a dumped MariaDB SQL to Postgres:
``` bash
# 1. create local mariadb container
docker run -d \
  --name mariadb \
  -e MARIADB_ROOT_PASSWORD=root \
  -e MARIADB_DATABASE=mydb \
  -p 3306:3306 \
  mariadb:latest

# 2. import dumped db sql file
docker exec -i mariadb mariadb -uroot -prootpassword mydb < /path/to/db.sql

# 3. run migration
docker run --rm -it \
dimitri/pgloader:latest \
pgloader \
mysql://root:root@host.docker.internal/johorZoo \
postgresql://postgres:postgres@host.docker.internal:5432/johorzoo
```

### User migration to Zitadel
- Authentication is now handled by AuthAPI backed by Zitadel, but Postgres still stores user data
- To perform migration, run `docker compose up -d --profile migration`
- Postgres customer and admin table will be updated to include `zitadel_id`, which refers to the user's ID in Zitadel
- API remains the same, and no changes to CMS or Admin app is required

### Addition to Ticket Group
- `ticket_group` table updated to include new columns `group_subtext_en`, `group_subtext_cn`, and `group_subtext_bm`.
- All APIs and models have been updated with this new property
- To perform migration, run the following command in Postgres. Note that this command also initializes the initial values for the 3 products (zoo, botanic garden, boat service)
``` sql
ALTER TABLE ticket_group
ADD COLUMN group_subtext_bm TEXT,
ADD COLUMN group_subtext_en TEXT,
ADD COLUMN group_subtext_cn TEXT;

UPDATE ticket_group
SET
    group_subtext_bm = CASE ticket_group_id
        WHEN 1 THEN 'Johor Bahru'
        WHEN 2 THEN 'Johor Bahru'
        WHEN 5 THEN 'Iskandar Puteri'
    END,
    group_subtext_en = CASE ticket_group_id
        WHEN 1 THEN 'Johor Bahru'
        WHEN 2 THEN 'Johor Bahru'
        WHEN 5 THEN 'Iskandar Puteri'
    END,
    group_subtext_cn = CASE ticket_group_id
        WHEN 1 THEN 'Johor Bahru'
        WHEN 2 THEN 'Johor Bahru'
        WHEN 5 THEN 'Iskandar Puteri'
    END
WHERE ticket_group_id IN (1, 2, 5);
```

### Addition of Advertising Tickets
- Advertising / promoted tickets will appear in ticket rail sections along side other products, but will be visually distinct.
- Note: currently this feature is very much a proof-of-concept. While it works, further improvements is likely needed for production deployment.
- New APIs (all requires Admin role):

| Method | Route | Description |
|----------|----------|----------|
| GET | /api/advertisingTickets | Get all advertising tickets |
| POST | /api/advertisingTickets | Create advertising ticket |
| PUT | /api/advertisingTickets | Update advertising ticket |
| DELETE | /api/advertisingTickets | Delete advertising ticket |
| POST | /api/advertisingTickets/railMenus | Assign advertising ticket to Rail Menu |
| DELETE | /api/advertisingTickets/railMenus | Remove advertising ticket to Rail Menu |

- To add support, run the following SQL command:
``` sql
CREATE TABLE IF NOT EXISTS advertising_ticket (
    advertising_ticket_id BIGSERIAL    PRIMARY KEY,
    advertisement_type    VARCHAR(50)  NOT NULL,
    advertiser            VARCHAR(255) NOT NULL DEFAULT '',
    color                 VARCHAR(20)  NULL,
    placement             INT          NOT NULL DEFAULT 1,
 
    title_bm              VARCHAR(255) NOT NULL DEFAULT '',
    title_en              VARCHAR(255) NOT NULL DEFAULT '',
    title_cn              VARCHAR(255) NOT NULL DEFAULT '',
 
    header_bm             VARCHAR(255) NOT NULL DEFAULT '',
    header_en             VARCHAR(255) NOT NULL DEFAULT '',
    header_cn             VARCHAR(255) NOT NULL DEFAULT '',
 
    desc_bm               TEXT         NOT NULL DEFAULT '',
    desc_en               TEXT         NOT NULL DEFAULT '',
    desc_cn               TEXT         NOT NULL DEFAULT '',
 
    action_button         VARCHAR(255) NULL,
    redirect_url          VARCHAR(1024) NULL,
    image_url             VARCHAR(1024) NULL,
 
    active_start_date     VARCHAR(255) NULL,
    active_end_date       VARCHAR(255) NULL,
    is_active             BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at            TIMESTAMP    NOT NULL,
    updated_at            TIMESTAMP    NOT NULL,
 
    CONSTRAINT chk_advertisement_type
        CHECK (advertisement_type IN ('brandImage', 'coupon', 'editorial', 'typographic'))
);
 
CREATE TABLE IF NOT EXISTS rail_menu_advertising_ticket (
    rail_menu_id          BIGINT    NOT NULL,
    advertising_ticket_id BIGINT    NOT NULL,
    created_at            TIMESTAMP NOT NULL,
    updated_at            TIMESTAMP NOT NULL,
    PRIMARY KEY (rail_menu_id, advertising_ticket_id)
);
```

