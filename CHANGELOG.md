# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Below 1.0.0, a breaking change bumps the minor version.

## [Unreleased]

## [1.1.0] - 2026-11-30

### Added

- Roles on the Manage users page: an Admin can make any other user an Admin or an ordinary user, and choose the role when adding a user. Nobody can change their own role, and the last Admin can't be demoted or deleted.
- Accent colour: each user can choose their primary colour (blue, pink, teal, amber or violet) in Edit mode. It applies to all their pages, is published with Done, and is included in homepage exports and imports, even when it is the default.

### Changed

- The default accent is now blue (#3e6ae1) instead of pink. Choose Pink in Edit mode to keep the old colour.
- The clock is larger, with the time on top and the date beneath.
- In the Icon library's edit dialog, Delete is a quiet button at the left of the Cancel and Save row, instead of a full-width button below it.
- On the Manage users page, each user has a role dropdown, and Delete is a trash icon button.

### Fixed

- A custom homepage title now shows in the header and tab title on every page, not only on the homepage.

## [1.0.0] - 2026-11-24

### Added

- GitHub Releases for each version, with binaries for Linux and Windows (amd64 and arm64), checksums and the changelog as release notes.

### Changed

- First stable release. The application behaves as in 0.3.0. From here, a breaking change to the environment variables, the data files or the URLs bumps the major version.

## [0.3.0] - 2026-11-24

### Added

- The Image URL field (on tiles and custom icons) accepts base64 `data:image/...` URLs. They are decoded locally, with no download, and checked like an upload.
- Export and import of custom icons, tucked away under "Export or import" on the Icon library page. The export is one file with every custom icon and its image. Importing it adds the icons and replaces any with the same slug.
- Custom icons built into the image (ABC iView, SBS On Demand, 10, 7plus, 9Now). They are searchable and read-only, and an Admin's custom icon with the same slug replaces them.
- Manage account page, which replaces Change password in the menu. It shows who you are and how many sections and tiles you have, and lets you change your password, sign out other devices, export your homepage with its icons to a file, import such a file, and reset your homepage back to the welcome screen. Users other than the Admin can also delete their account after re-entering their password. Reset and delete ask for confirmation first, and Escape cancels the reset and delete confirmation pages.

### Changed

- A section can have an empty title, when renaming it in Edit mode or in an imported file. The homepage then shows no heading for it.
- File uploads (tile icons, custom icons and homepage import) use a drop zone: drag a file onto it, or click it to choose one.
- Manage users and the Icon library share one page layout, a heading and short hint ruled off above separated sections, and leave more space above Back to homepage.
- Icon library comes before Manage users in the menu.
- The Starter Set now has Video, Audio, Everyday and Artificial Intelligence sections, with Australian streaming services that use the built-in icons and fullscreen tiles where they suit.
- Tiles are about 14% larger, from 64px up to 128px square depending on screen width.

### Removed

- The fullscreen button at the top right of the page, which doesn't work in the Tesla browser. Use a tile's Open fullscreen option instead.

### Fixed

- Errors from Change password and the import forms (account and Icon library) show inside the opened form, scrolled into view, instead of at the top of the page.
- Damaged, truncated or oversize (over 16 megapixels) images are refused when uploaded, downloaded, decoded from a `data:` URL or imported, instead of being saved as broken icons.
- Escape sometimes had to be pressed more than once before it left a page.

## [0.2.1] - 2026-11-23

### Added

- "Open fullscreen" option on a tile. The tile then links through YouTube's redirect page, which the Tesla browser shows fullscreen.

## [0.2.0] - 2026-11-23

### Added

- Custom icons: Admins can add, edit and delete their own icons on the Icon library page, from an upload, an image URL or a site's own icon. They are kept in `library-local.json` and `library-icons/` on the data volume, apart from the downloaded catalogues, and are searched together with them.
- Audit log on the console: sign-ins, sign-outs, password changes and resets, user, tile, section and Icon library changes, every request to a remote resource, and all errors.
- Sign-in lockouts against password guessing. After 5 wrong passwords for a username, or 20 from one address, within 15 minutes, sign-in shows "Too many failed attempts" and refuses even the right password for a minute. The wait doubles each time it happens again, up to an hour, and a successful sign-in clears the username's count. The current-password check on Change password has the same limit. Every spelling of a username that sign-in accepts shares one count. Counts reset when the server restarts.
- `TRUSTED_PROXIES` setting for servers behind a reverse proxy. `X-Forwarded-For` is only believed from the proxies listed, and is used for the address limit and the audit log. Without it, every client behind the proxy shares the proxy's address and one limit.
- Escape leaves Edit mode by cancelling the Draft, after asking if it has unsaved changes. A Cancel from a tab that hasn't seen the Draft's latest changes, for example after editing in another tab, is refused instead of discarding them.

### Changed

- **Breaking for internal icons:** icon downloads (Image URL, From site, custom icons) now refuse loopback, private, link-local, carrier-grade NAT and multicast addresses, including after DNS and redirects, so tile editors can't use the server to reach internal services. Set `ICON_ALLOWED_NETWORKS` to the networks whose icons should still be fetched. Proxy environment variables are no longer used for these downloads.
- A tile saved from the Library tab with no icon picked now gets the letter placeholder and no longer contacts the site. Use the From site tab to fetch the site's icon.
- The Icon library page is a two-column layout: custom icons as a grid that opens edit dialogs, and the catalogues and licences in a side panel.
- Tiles in Edit mode use pencil and trash icon buttons instead of "Edit" and "✕".
- The menu has a separator between the admin links and Change password.

## [0.1.0] - 2026-11-23

### Added

- Launcher homepage for the Tesla in-car browser, fluid from phone to desktop, with Sections of icon Tiles.
- Edit mode with a Draft that is published with Done or discarded with Cancel: add, remove and edit Sections and Tiles, drag and drop between Sections, and a wrap or horizontal scroll setting.
- Multi-user accounts with bcrypt passwords and long-lived signed cookie sessions. The first user is the Admin, who can create users, reset passwords and delete users.
- Starter Set or empty Homepage, chosen at first login.
- Icon library searchable from the tile dialog, covering Dashboard Icons, Simple Icons, selfh.st (CC BY 4.0, credited in the app) and LobeHub, cached locally and refreshed manually by the Admin.
- Icons by upload, by image URL or fetched from the site, with a letter placeholder as the fallback.
- Per-tile Plate background colour and padding (0 to 30%) for any icon.
- Container image published to GHCR for amd64 and arm64 by GitHub Actions.

[Unreleased]: https://github.com/lethek/tesla-homepage/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/lethek/tesla-homepage/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/lethek/tesla-homepage/compare/v0.3.0...v1.0.0
[0.3.0]: https://github.com/lethek/tesla-homepage/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/lethek/tesla-homepage/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/lethek/tesla-homepage/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/lethek/tesla-homepage/releases/tag/v0.1.0
