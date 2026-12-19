<div align="center">
  <img src="/docs/src/assets/lilbox.svg" height="200"/>
</div>

<h1 align="center" style="margin-top: -10px;"> HomeBOM (HomeBox + BOM &amp; Build Management) </h1>

> **HomeBOM** is an enhanced fork of [HomeBox](https://github.com/sysadminsmedia/homebox) (`homebom` branch) tailored for electronics hobbyists, robotics makers, and hardware prototyping. It adds **Bill of Materials (BOM) / Build management** and **multi-purchase lot tracking** while preserving HomeBox's lightweight Go + SQLite single-container architecture.

### HomeBOM Extensions
- **🔧 Builds &amp; BOM Management (`/builds`)**:
  - Create builds (`Draft` / `Built` / `Disassembled`) and link existing inventory parts with required quantities and notes—without splitting item records.
  - Automatic calculation of **Total Cost**, **Shortages**, and **Buildable Count**.
  - Tracks **Total Stock**, **In Use** (consumed in builds), and **Available** quantities side-by-side, with confirmation prompts when exceeding available stock.
  - One-click **Consume Stock &amp; Build** and **Release Stock** (with atomic transactions and restore-on-delete option).
- **🔁 Reverse Lookup ("Used in Builds")**:
  - Item detail pages show all builds using that part, total quantity used, and stock breakdown.
- **📊 Stock Value &amp; Built Value Dashboard**:
  - Home quick statistics split asset value into **Stock Value** (unused inventory) and **Built Value** (parts consumed in active builds), summed as **Total Value**.
- **🛒 Multi-Purchase History &amp; Order Links**:
  - Record multiple purchases per item (`quantity`, `unitPrice`, `purchaseDate`, `purchaseFrom`, `sku`, `orderNumber`, `purchaseUrl`, `notes`) with automatic stock addition and weighted-average unit price calculation.
  - Clickable order number links (with AliExpress / Amazon order history fallback) and duplicate `orderNumber` (`409 Conflict`) guard for `n8n` automation.

### Running HomeBOM (`homebom` branch)

```bash
git clone -b homebom https://github.com/nando256/homebom.git HomeBOM
cd HomeBOM
docker compose build
docker compose up -d
```

> For production use, mount a persistent volume (e.g. `./data:/data`), set a random `HBOX_AUTH_API_KEY_PEPPER`, and set `HBOX_OPTIONS_ALLOW_REGISTRATION=true` for initial account creation.

### HomeBOM Screenshots
![HomeBOM Dashboard (Stock & Built Value)](.github/screenshots/homebom-dashboard.png)
![HomeBOM Builds Card View](.github/screenshots/homebom-builds-card.png)
![HomeBOM Build Detail & BOM](.github/screenshots/homebom-build-detail.png)
![HomeBOM Search Table View](.github/screenshots/homebom-search-table.png)

---

## What is HomeBox (Upstream)

HomeBox is the inventory and organization system built for the Home User! With a focus on simplicity and ease of use, Homebox is the perfect solution for your home inventory, organization, and management needs. While developing this project, We've tried to keep the following principles in mind:

- 🧘 _Simple but Expandable_ - Homebox is designed to be simple and easy to use. No complicated setup or configuration required. But expandable to whatever level of infrastructure you want to put into it.
- 🚀 _Blazingly Fast_ - Homebox is written in Go, which makes it extremely fast and requires minimal resources to deploy. In general, idle memory usage is less than 50MB for the whole container.
- 📦 _Portable_ - Homebox is designed to be portable and run on anywhere. We use SQLite and an embedded Web UI to make it easy to deploy, use, and backup.

### Key Features
- 📇 Rich Organization - Organize your items into categories, locations, and tags. You can also create custom fields to store additional information about your items.
- 🔍 Powerful Search - Quickly find items in your inventory using the powerful search feature.
- 📸 Image Upload - Upload images of your items to make it easy to identify them.
- 📄 Document and Warranty Tracking - Keep track of important documents and warranties for your items.
- 💰 Purchase & Maintenance Tracking - Track purchase dates, prices, and maintenance schedules for your items.
- 📱 Responsive Design - Homebox is designed to work on any device, including desktops, tablets, and smartphones.

## Screenshots
![Login Screen](.github/screenshots/1.png)
![Dashboard](.github/screenshots/2.png)
![Item View](.github/screenshots/3.png)
![Create Item](.github/screenshots/9.png)
![Search](.github/screenshots/8.png)

You can also try the demo instances of Homebox:
- [Demo](https://demo.homebox.software)
- [Nightly](https://nightly.homebox.software)

## Quick Start

[Configuration & Docker Compose](https://homebox.software/en/quick-start/)

```bash
# Save pepper to local file
openssl rand -base64 48 > hbox.pepper
chmod 400 hbox.pepper
# If using the rootless or hardened image, ensure data 
# folder has correct permissions
mkdir -p /path/to/data/folder
chown 65532:65532 -R /path/to/data/folder
docker run -d \
  --name homebox \
  --restart unless-stopped \
  --publish 3100:7745 \
  --env TZ=Europe/Bucharest \
  --env HBOX_AUTH_API_KEY_PEPPER=$(cat hbox.pepper) \
  --volume /path/to/data/folder/:/data \
  ghcr.io/sysadminsmedia/homebox:latest
# ghcr.io/sysadminsmedia/homebox:latest-rootless
# ghcr.io/sysadminsmedia/homebox:latest-hardened
```

## Credits
- HomeBOM by [@nando256](https://github.com/nando256)
- Based on [HomeBox](https://github.com/sysadminsmedia/homebox) (original project by [@hay-kot](https://github.com/hay-kot))

## License
This project is licensed under the **GNU Affero General Public License v3.0 (AGPL-3.0)** — see the [LICENSE](LICENSE) file for details.
HomeBOM is a modified fork of [sysadminsmedia/homebox](https://github.com/sysadminsmedia/homebox) (modified starting December 2026 to add BOM/Build management, multi-purchase tracking, and search enhancements).
