# Changelog

All notable changes to this project are documented here. Versions follow Semantic Versioning.

## [v1.0.0] - 2026-12-03

### Changed
- Rebranded the login page and panel identity to huzf.
- Set the panel release version to 1.0.0.
- Pointed panel release/install links to `Mr-huzhifei/huzf-vpn`.
- Added independent panel `version.json` and Xray `xray-version-list.json` channels, both initialized at `v1.0.0`.
- Added independent panel version manifest and Xray kernel manifest flows; panel and kernel versions are tracked separately.
- Rewrote the English README for this project and documented the tag-based release model.
- Renamed the Linux management command, executable and service to `huzf`.
- Renamed service assets and package artifacts to use the `huzf` brand.

### Preserved
- Backend authentication and panel logic.
- Application and Xray logging behavior.
- Existing runtime paths and service names for installation compatibility.
