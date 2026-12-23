# Changelog

## [2.84.0](https://github.com/phrase/strings-openapi/compare/cli-v2.83.0...cli-v2.84.0) (2026-12-22)


### Features

* **API:** add git_access_token to repo syncs ([#1469](https://github.com/phrase/strings-openapi/issues/1469)) ([30406ae](https://github.com/phrase/strings-openapi/commit/30406ae8d83c2381c1ddd77776f31782b3287463))
* **CLI:** add --paginate to list commands ([#1452](https://github.com/phrase/strings-openapi/issues/1452)) ([711666e](https://github.com/phrase/strings-openapi/commit/711666e43eb69cba3b7591464631141d74226036))


### Bug Fixes

* **API:** mark id as required in response schemas ([#1468](https://github.com/phrase/strings-openapi/issues/1468)) ([7f520cc](https://github.com/phrase/strings-openapi/commit/7f520cc4a7f5deef42b63502e6d4c4631d8ddc85))

## [2.83.0](https://github.com/phrase/strings-openapi/compare/cli-v2.82.0...cli-v2.83.0) (2026-12-18)


### Features

* **API:** add access_token field to repo sync update ([#1442](https://github.com/phrase/strings-openapi/issues/1442)) ([7a0cde6](https://github.com/phrase/strings-openapi/commit/7a0cde6d3dc36f402d34b0a2f71e125aeb93096a))
* **CLI:** support Phrase Platform auth (service accounts, API token exchange) #STRINGS-5389 ([#1471](https://github.com/phrase/strings-openapi/issues/1471)) ([7545b23](https://github.com/phrase/strings-openapi/commit/7545b233d62a8ad585e1302deabfc54a08882ff3))


### Bug Fixes

* **API:** correct automation path parameters and align automation schemas ([#1457](https://github.com/phrase/strings-openapi/issues/1457)) ([820374b](https://github.com/phrase/strings-openapi/commit/820374b7181f2a71d68f6387782bd79a6900cb06))
* **API:** correct screenshot marker update/delete paths and marker schema ([#1456](https://github.com/phrase/strings-openapi/issues/1456)) ([6ad7f4f](https://github.com/phrase/strings-openapi/commit/6ad7f4f7e8e999cb21a21254432c8a52a691dcc8))
* **API:** improve patch /projects/{project_id}/screenshots/{id} documentation ([#1190](https://github.com/phrase/strings-openapi/issues/1190)) ([bf1e10b](https://github.com/phrase/strings-openapi/commit/bf1e10b8043e166208a70946d4f4cd19761fa0a5))
* **API:** improve post /projects/{project_id}/figma_attachments/{figma_attachment_id}/keys documentation ([#1184](https://github.com/phrase/strings-openapi/issues/1184)) ([2ddd3fe](https://github.com/phrase/strings-openapi/commit/2ddd3fe8cbfc8893886d87c2e863cfa918b32113))
* **CLI:** retry locale downloads on gateway errors ([#1451](https://github.com/phrase/strings-openapi/issues/1451)) ([2e357bd](https://github.com/phrase/strings-openapi/commit/2e357bd20d948539b04862f2ca6e2f84a0641c6d))

## [2.82.0](https://github.com/phrase/strings-openapi/compare/cli-v2.81.0...cli-v2.82.0) (2026-12-08)


### Features

* **API:** add content_group_id to project endpoints #STRINGS-5083 ([#1432](https://github.com/phrase/strings-openapi/issues/1432)) ([7f32645](https://github.com/phrase/strings-openapi/commit/7f3264583deadb1826eb3530752d145cdfa9250f))


### Bug Fixes

* **CLI:** mask access token in debug output and init errors #STRINGS-5208 ([#1433](https://github.com/phrase/strings-openapi/issues/1433)) ([b930dce](https://github.com/phrase/strings-openapi/commit/b930dceaf1b3577985fc619f6538a326c4947120))

## [2.81.0](https://github.com/phrase/strings-openapi/compare/cli-v2.80.0...cli-v2.81.0) (2026-12-07)


### Features

* **CLI:** pin a tag slot to one value, e.g. {extension=stringsdict} #STRINGS-5167 ([#1430](https://github.com/phrase/strings-openapi/issues/1430)) ([ccaafc8](https://github.com/phrase/strings-openapi/commit/ccaafc879e8b1db92e5dcd1f2b485ff435a0504d))

## [2.80.0](https://github.com/phrase/strings-openapi/compare/cli-v2.79.0...cli-v2.80.0) (2026-12-04)


### Features

* **CLI:** show progress during pull/push --parallel #STRINGS-5160 ([#1428](https://github.com/phrase/strings-openapi/issues/1428)) ([a9f7c45](https://github.com/phrase/strings-openapi/commit/a9f7c45337e6e80c86b2e37a98f494d37c822e4d))


### Bug Fixes

* **CLI:** replace the 30 minute pull limit with an idle timeout ([#1427](https://github.com/phrase/strings-openapi/issues/1427)) ([8723853](https://github.com/phrase/strings-openapi/commit/8723853ac6610d26c816ebbfc9de8e12824f29d0))

## [2.79.0](https://github.com/phrase/strings-openapi/compare/cli-v2.78.1...cli-v2.79.0) (2026-12-03)


### Features

* **API:** Adjust job_template_locale properties ([#772](https://github.com/phrase/strings-openapi/issues/772)) ([5f0370f](https://github.com/phrase/strings-openapi/commit/5f0370f3e036bc8e60ef4645acb6c9194e0be8c3))
* **CLI:** derive tags from file path slots on push and pull #STRINGS-5103 ([#1418](https://github.com/phrase/strings-openapi/issues/1418)) ([664bd4d](https://github.com/phrase/strings-openapi/commit/664bd4d0e993083c7715c198ea8cc22f0dd669ec))

## [2.78.1](https://github.com/phrase/strings-openapi/compare/cli-v2.78.0...cli-v2.78.1) (2026-12-01)


### Bug Fixes

* **API:** allow empty translation content on create #STRINGS-3658 ([#1409](https://github.com/phrase/strings-openapi/issues/1409)) ([5fefe21](https://github.com/phrase/strings-openapi/commit/5fefe2154155e529c0958f9376990189b5c58a1f))

## [2.78.0](https://github.com/phrase/strings-openapi/compare/cli-v2.77.0...cli-v2.78.0) (2026-11-30)


### Features

* **CLI:** add --parallel and --concurrency flags to phrase push #STRINGS-5066 ([#1407](https://github.com/phrase/strings-openapi/issues/1407)) ([68fea89](https://github.com/phrase/strings-openapi/commit/68fea8982d2565e64c8b79f1fe1b5dc60d58bf09))

## [2.77.0](https://github.com/phrase/strings-openapi/compare/cli-v2.76.0...cli-v2.77.0) (2026-11-30)


### Features

* **CLI:** add --concurrency flag to pull --parallel #STRINGS-5053 ([#1403](https://github.com/phrase/strings-openapi/issues/1403)) ([5342007](https://github.com/phrase/strings-openapi/commit/5342007693978a73cb2be282ec217dc59a4f1f7a))
* **cli:** add skip_empty push config option #STRINGS-5035 ([#1401](https://github.com/phrase/strings-openapi/issues/1401)) ([1fcf08a](https://github.com/phrase/strings-openapi/commit/1fcf08a4cbbdf1fc23998f415dd7a63221782eca))
* **CLI:** raise default pull --parallel concurrency to 8 #STRINGS-5052 ([#1402](https://github.com/phrase/strings-openapi/issues/1402)) ([280950d](https://github.com/phrase/strings-openapi/commit/280950dc338e39b37e8b1cd814ca78261bfe324c))

## [2.76.0](https://github.com/phrase/strings-openapi/compare/cli-v2.75.0...cli-v2.76.0) (2026-11-24)


### Features

* **API:** add automatic field to repo sync event responses, deprecate auto_import #STRINGS-4942 ([#1393](https://github.com/phrase/strings-openapi/issues/1393)) ([f63d8e9](https://github.com/phrase/strings-openapi/commit/f63d8e9e6ecb37878007c0e1ef5c079337ab4134))

## [2.75.0](https://github.com/phrase/strings-openapi/compare/cli-v2.74.1...cli-v2.75.0) (2026-11-24)


### Features

* **API:** add project note endpoints and note field to project details ([#1382](https://github.com/phrase/strings-openapi/issues/1382)) ([d8a7dce](https://github.com/phrase/strings-openapi/commit/d8a7dce5ba70d133f457a58512b6234228a8d989))


### Bug Fixes

* **cli:** pin release job to ubuntu-24.04 to fix Windows installer build ([#1385](https://github.com/phrase/strings-openapi/issues/1385)) ([cf83296](https://github.com/phrase/strings-openapi/commit/cf83296fdc8720b905e72dbe038b40376b42bd54))

## [2.74.1](https://github.com/phrase/strings-openapi/compare/cli-v2.74.0...cli-v2.74.1) (2026-11-23)


### Bug Fixes

* **cli:** drop QEMU setup and make Windows installer non-fatal in release ([#1383](https://github.com/phrase/strings-openapi/issues/1383)) ([5da8b17](https://github.com/phrase/strings-openapi/commit/5da8b175d3024bbe49f543e577053e8bb046636f))

## [2.74.0](https://github.com/phrase/strings-openapi/compare/cli-v2.73.0...cli-v2.74.0) (2026-11-23)


### Features

* **API:** add owner, export_triggers, and export_schedule to repo sync responses and request bodies #STRINGS-4401 ([#1370](https://github.com/phrase/strings-openapi/issues/1370)) ([8889946](https://github.com/phrase/strings-openapi/commit/8889946d3608a53b436e8c0e7dd8b5765687e916))
* **CLI:** retry requests on 429 concurrency and rate limit responses #STRINGS-4937 ([#1379](https://github.com/phrase/strings-openapi/issues/1379)) ([e26155b](https://github.com/phrase/strings-openapi/commit/e26155bd8192494d1ca0e17a22392295f40d27f6))

## [2.73.0](https://github.com/phrase/strings-openapi/compare/cli-v2.72.0...cli-v2.73.0) (2026-11-05)


### Features

* **API:** add linked_key field to key list responses #STRINGS-4425 ([#1361](https://github.com/phrase/strings-openapi/issues/1361)) ([e2cd0cd](https://github.com/phrase/strings-openapi/commit/e2cd0cdf327bed106f7c37f97324e77e997f0994))

## [2.72.0](https://github.com/phrase/strings-openapi/compare/cli-v2.71.0...cli-v2.72.0) (2026-11-04)


### Features

* **API:** add exclude_linked_child_keys to jobs and job templates #STRINGS-4424 ([#1356](https://github.com/phrase/strings-openapi/issues/1356)) ([46690ee](https://github.com/phrase/strings-openapi/commit/46690ee15758d6d500aa5eec5e264f1686f50200))
* **API:** add uploads array to repo sync import event show response #STRINGS-3739 ([#1342](https://github.com/phrase/strings-openapi/issues/1342)) ([b5a07de](https://github.com/phrase/strings-openapi/commit/b5a07decfa83958869e9ce9363d45646cc8fa523))

## [2.71.0](https://github.com/phrase/strings-openapi/compare/cli-v2.70.0...cli-v2.71.0) (2026-10-23)


### Features

* **API:** add terms_count field to glossary responses #STRINGS-3924 ([#1334](https://github.com/phrase/strings-openapi/issues/1334)) ([9eab4dc](https://github.com/phrase/strings-openapi/commit/9eab4dcc28074b581934d603ec6f653efe100d72))


### Bug Fixes

* **API:** make clearable string fields on update endpoints nullable #STRINGS-3652 ([#1326](https://github.com/phrase/strings-openapi/issues/1326)) ([3eb4b6f](https://github.com/phrase/strings-openapi/commit/3eb4b6fe2481f5ad199ae5e3c88eaecabc4d62da))
* **API:** make translation content and key description nullable #STRINGS-3652 ([#1325](https://github.com/phrase/strings-openapi/issues/1325)) ([2f18702](https://github.com/phrase/strings-openapi/commit/2f1870215d4c84a382ab3cfa76dd9f922dad5903))

## [2.70.0](https://github.com/phrase/strings-openapi/compare/cli-v2.69.1...cli-v2.70.0) (2026-10-22)


### Features

* **API:** add include_branches field to automations request and response #STRINGS-3748 ([#1329](https://github.com/phrase/strings-openapi/issues/1329)) ([0219fce](https://github.com/phrase/strings-openapi/commit/0219fce491ceaa02a78ffddb72349ea27cd56d47))
* **API:** add page/per_page params to repo_syncs list endpoint #STRINGS-3518 ([#1297](https://github.com/phrase/strings-openapi/issues/1297)) ([414261f](https://github.com/phrase/strings-openapi/commit/414261fe370337ed78dd4a5144c98132bc91ee7a))
* **API:** add status filter to webhook deliveries list ([#1317](https://github.com/phrase/strings-openapi/issues/1317)) ([3890f8c](https://github.com/phrase/strings-openapi/commit/3890f8cef2fc7195b0920ccfc2b323c72b56d5ca))


### Bug Fixes

* **API:** add review_due_date to job create and update requests #STRINGS-3938 ([#1333](https://github.com/phrase/strings-openapi/issues/1333)) ([312388b](https://github.com/phrase/strings-openapi/commit/312388b1f53e463455022cc1601f01d1a2aa65e7))
* **API:** move job update branch param from body to query #STRINGS-3488 ([#1306](https://github.com/phrase/strings-openapi/issues/1306)) ([a8f2673](https://github.com/phrase/strings-openapi/commit/a8f267314ff1b1a3e3848df1b15cc5647ba434cb))
* **cli:** add testify to Go template to stop build-cli failures ([#1311](https://github.com/phrase/strings-openapi/issues/1311)) ([715f835](https://github.com/phrase/strings-openapi/commit/715f835a6fece54886bb7c93d0ca1fbae2e26209))
* **cli:** retry locale downloads on transport errors ([#1315](https://github.com/phrase/strings-openapi/issues/1315)) ([98121e5](https://github.com/phrase/strings-openapi/commit/98121e5aa48b3ac2a2f97b5b832520f30ef4253b))
* **cli:** sync go.sum with go.mod to fix build-cli CI ([#1310](https://github.com/phrase/strings-openapi/issues/1310)) ([eb23bcf](https://github.com/phrase/strings-openapi/commit/eb23bcf8bb62303e88cc2885ba4c4ec3ac71bc8d))

## [2.69.1](https://github.com/phrase/strings-openapi/compare/cli-v2.69.0...cli-v2.69.1) (2026-09-23)


### Bug Fixes

* **cli:** bump homebrew formula action to v10 to fix safe_system error ([#1278](https://github.com/phrase/strings-openapi/issues/1278)) ([f32ea33](https://github.com/phrase/strings-openapi/commit/f32ea3339664c4211d7de7bf7c155c896801c008))
* **cli:** bump release build GOVERSION to 1.27.1 ([#1292](https://github.com/phrase/strings-openapi/issues/1292)) ([5c061ab](https://github.com/phrase/strings-openapi/commit/5c061ab3747886c1331f1f1f2f96b1895d3d1f6b))

## [2.69.0](https://github.com/phrase/strings-openapi/compare/cli-v2.68.0...cli-v2.69.0) (2026-09-23)


### Features

* **API:** Add /languages documentation ([#1279](https://github.com/phrase/strings-openapi/issues/1279)) ([e273b56](https://github.com/phrase/strings-openapi/commit/e273b5697172726ae7256450648f56489cd36b8f))
* **API:** add owner_id parameter to job template create and update endpoints #STRINGS-3477 ([#1287](https://github.com/phrase/strings-openapi/issues/1287)) ([8dd71f9](https://github.com/phrase/strings-openapi/commit/8dd71f958b69d4a59d8c646f9b69d8154312dce6))
* **API:** add X-Rate-Limit-Reason header to 429 responses STRINGS-3504 ([#1288](https://github.com/phrase/strings-openapi/issues/1288)) ([a109a3d](https://github.com/phrase/strings-openapi/commit/a109a3d2a3cf464b327fc2fc594742433291d578))
* **API:** document GET /projects/{project_id}/members list endpoint STRINGS-3471 ([#1276](https://github.com/phrase/strings-openapi/issues/1276)) ([fbf8448](https://github.com/phrase/strings-openapi/commit/fbf844851b3fa67604c55fe8b16166006a89b74f))

## [2.68.0](https://github.com/phrase/strings-openapi/compare/cli-v2.67.2...cli-v2.68.0) (2026-09-17)


### Features

* **API:** add Checks API endpoints ([#1242](https://github.com/phrase/strings-openapi/issues/1242)) ([0be2f2c](https://github.com/phrase/strings-openapi/commit/0be2f2c9f17f2488a936387e4f6824760c3b6a7c))
* **API:** add created_since filter to check issues list #STRINGS-3043 ([#1256](https://github.com/phrase/strings-openapi/issues/1256)) ([01f2da7](https://github.com/phrase/strings-openapi/commit/01f2da7da6fcae20ca8d76d1e8ab42a7f31a8918))
* **API:** add machine translation settings and locale provider mapping endpoints #STRINGS-2977 ([#1252](https://github.com/phrase/strings-openapi/issues/1252)) ([eeb265f](https://github.com/phrase/strings-openapi/commit/eeb265f432a2ae9c43fdc2f41ad09a01ef35690d))
* **API:** add name filter query parameter to spaces list #STRINGS-3036 ([#1267](https://github.com/phrase/strings-openapi/issues/1267)) ([3b54f73](https://github.com/phrase/strings-openapi/commit/3b54f73252698dd93411cfaffff3a97ea114be92))
* **API:** document tm_ids and term_base_ids params on projects API ([#1244](https://github.com/phrase/strings-openapi/issues/1244)) ([c8a2eea](https://github.com/phrase/strings-openapi/commit/c8a2eeab870236e46a8f87770c5499f0d6ffd2ca))
* **API:** document translation_keys_sort_collation on /projects endpoints ([#1270](https://github.com/phrase/strings-openapi/issues/1270)) ([0a22b46](https://github.com/phrase/strings-openapi/commit/0a22b467aa077a1743546bc53add0628c8c05927))


### Bug Fixes

* **cli:** guard nil file panic in generated download commands ([#1241](https://github.com/phrase/strings-openapi/issues/1241)) ([e8f3f61](https://github.com/phrase/strings-openapi/commit/e8f3f61d87148d1e14c963b6324059bd08b4d056))

## [2.67.2](https://github.com/phrase/strings-openapi/compare/cli-v2.67.1...cli-v2.67.2) (2026-08-25)


### Bug Fixes

* **cli:** pin Inno Setup installer download to a GitHub release ([#1239](https://github.com/phrase/strings-openapi/issues/1239)) ([16e6117](https://github.com/phrase/strings-openapi/commit/16e6117e8d1caf477d300b4731826ea2ce282bf8))

## [2.67.1](https://github.com/phrase/strings-openapi/compare/cli-v2.67.0...cli-v2.67.1) (2026-08-24)


### Bug Fixes

* **cli:** verify build against pinned phrase-go version before release ([#1237](https://github.com/phrase/strings-openapi/issues/1237)) ([4566526](https://github.com/phrase/strings-openapi/commit/4566526019c25edf5e6c266cc93ac7405f823c7a))

## [2.67.0](https://github.com/phrase/strings-openapi/compare/cli-v2.66.1...cli-v2.67.0) (2026-08-24)


### Features

* **API:** add automation events list endpoints #STRINGS-2826 ([#1227](https://github.com/phrase/strings-openapi/issues/1227)) ([c0ffc83](https://github.com/phrase/strings-openapi/commit/c0ffc839d71105d16b7633f8fea68ff08fbbb5fa))
* **API:** add key format annotations list endpoint #STRINGS-3028 ([#1222](https://github.com/phrase/strings-openapi/issues/1222)) ([c43cc32](https://github.com/phrase/strings-openapi/commit/c43cc32cd6eadad3d7e2a49e31ca8f070033cf73))
* **API:** add pre_translations resource to API ([#1224](https://github.com/phrase/strings-openapi/issues/1224)) ([d4ca2d0](https://github.com/phrase/strings-openapi/commit/d4ca2d0a1a47c10ac4b6f0bbe812b52d44974c5c))


### Bug Fixes

* **API:** extract cldr_version enum to fix TypeScript client build ([#1223](https://github.com/phrase/strings-openapi/issues/1223)) ([9a3aa7f](https://github.com/phrase/strings-openapi/commit/9a3aa7f8f1cb61676e554db5e72777a347805a53))
* **API:** improve get /projects/{project_id}/keys/{id}/key_links documentation ([#1188](https://github.com/phrase/strings-openapi/issues/1188)) ([41ae4c9](https://github.com/phrase/strings-openapi/commit/41ae4c93f946012032f41c4f206f53c97121d264))
* **API:** improve post /icu/skeleton documentation ([#1187](https://github.com/phrase/strings-openapi/issues/1187)) ([1bbf2dc](https://github.com/phrase/strings-openapi/commit/1bbf2dcf6306742bc802ff12d9d6ae6962c4182e))
* **CLI:** restore empty-file download when a tag filter matches nothing ([#1235](https://github.com/phrase/strings-openapi/issues/1235)) ([d7d4344](https://github.com/phrase/strings-openapi/commit/d7d43443151bb1433e5ad1c16c270847be0d0923))
* **ruby:** pin link-header-parser to &gt;=7.0 and fix its new keyword arg ([#1229](https://github.com/phrase/strings-openapi/issues/1229)) ([34b7d82](https://github.com/phrase/strings-openapi/commit/34b7d8292cd0ea56da3c2f51d1fc76705b7910cd))

## [2.66.1](https://github.com/phrase/strings-openapi/compare/cli-v2.66.0...cli-v2.66.1) (2026-06-29)


### Bug Fixes

* **API:** improve delete /projects/{project_id}/keys/{id}/key_links documentation ([#1193](https://github.com/phrase/strings-openapi/issues/1193)) ([b0b2e3f](https://github.com/phrase/strings-openapi/commit/b0b2e3f03407fb59dff1fd6004cf77d7a0aab503))
* **API:** improve delete /projects/{project_id}/keys/{id}/key_links/{child_key_id} documentation ([#1194](https://github.com/phrase/strings-openapi/issues/1194)) ([c0055b4](https://github.com/phrase/strings-openapi/commit/c0055b46575dfdaec95ee6e13f59b68015493f8b))

## [2.66.0](https://github.com/phrase/strings-openapi/compare/cli-v2.65.0...cli-v2.66.0) (2026-06-25)


### Features

* **API:** Add language_ai_profile to locales ([#1207](https://github.com/phrase/strings-openapi/issues/1207)) ([1dbfc65](https://github.com/phrase/strings-openapi/commit/1dbfc65767a9feead5ec18b35f306b728d7b2779))
* **API:** add name field to repo sync schema and create endpoint ([#1203](https://github.com/phrase/strings-openapi/issues/1203)) ([ed5dabd](https://github.com/phrase/strings-openapi/commit/ed5dabdc5483e98ac3742466272e9de2f7949a56))
* **API:** Add translation_key_prefix and filter_by_prefix to async locale download ([#1210](https://github.com/phrase/strings-openapi/issues/1210)) ([9c0dd12](https://github.com/phrase/strings-openapi/commit/9c0dd12d938626d49ee828b6eedf6692d4669414))
* **API:** document branch compare output ([#1151](https://github.com/phrase/strings-openapi/issues/1151)) ([f082775](https://github.com/phrase/strings-openapi/commit/f0827755e1c6d6c3f66f10db5e6c26dc5003a679))
* **API:** include review_due_date in job responses ([#1205](https://github.com/phrase/strings-openapi/issues/1205)) ([649d5ab](https://github.com/phrase/strings-openapi/commit/649d5ab6001f46f8c785d8d73cb13ac2062d179b))


### Bug Fixes

* **API:** improve get /formats documentation ([#1196](https://github.com/phrase/strings-openapi/issues/1196)) ([46fd53b](https://github.com/phrase/strings-openapi/commit/46fd53bda361a5b928147ab965515c29dbf887d3))
* **cli:** detect file upload params by type, and run CLI build on PRs ([#1209](https://github.com/phrase/strings-openapi/issues/1209)) ([86adf6a](https://github.com/phrase/strings-openapi/commit/86adf6a0e7f6023684803ca5e5ee8ba2507543b1))

## [2.65.0](https://github.com/phrase/strings-openapi/compare/cli-v2.64.0...cli-v2.65.0) (2026-06-11)


### Features

* **API:** add fallback_for_unverified_translations param to locale d… ([#1148](https://github.com/phrase/strings-openapi/issues/1148)) ([9ef6248](https://github.com/phrase/strings-openapi/commit/9ef6248aae14d9bd65eee9ea3554f03c6f9331cb))

## [2.64.0](https://github.com/phrase/strings-openapi/compare/cli-v2.63.0...cli-v2.64.0) (2026-06-04)


### Features

* **API:** add automation_id and job_template_id fields to job responses ([#1149](https://github.com/phrase/strings-openapi/issues/1149)) ([eae51a3](https://github.com/phrase/strings-openapi/commit/eae51a300f71f30b84fdbc91c6f92058a1772138))
* **API:** align and improve API coverage across v2 endpoints ([#1145](https://github.com/phrase/strings-openapi/issues/1145)) ([b27394b](https://github.com/phrase/strings-openapi/commit/b27394bd102f2aee4dd468e3c2fff355018ec59c))


### Bug Fixes

* **API:** branching: align operations with the backend behavior ([#1136](https://github.com/phrase/strings-openapi/issues/1136)) ([b0e0c8e](https://github.com/phrase/strings-openapi/commit/b0e0c8ed692be75ea55e761e49df8c35fb17df56))

## [2.63.0](https://github.com/phrase/strings-openapi/compare/cli-v2.62.0...cli-v2.63.0) (2026-05-15)


### Features

* **API:** Add q search param to locales list endpoint ([#1127](https://github.com/phrase/strings-openapi/issues/1127)) ([24f3a73](https://github.com/phrase/strings-openapi/commit/24f3a73ded885e4b855ad51547990af032dd2b26))

## [2.62.0](https://github.com/phrase/strings-openapi/compare/cli-v2.61.0...cli-v2.62.0) (2026-05-05)


### Features

* **repo_syncs:** add API docs for create endpoint [SCD-933] ([#1113](https://github.com/phrase/strings-openapi/issues/1113)) ([3f65e16](https://github.com/phrase/strings-openapi/commit/3f65e16f6aeb074b933c7d7899197a1884c32865))
* **tags:** Add q search param to tags list endpoint ([#1122](https://github.com/phrase/strings-openapi/issues/1122)) ([b1342c6](https://github.com/phrase/strings-openapi/commit/b1342c6b94f2f9256d5d0f093ef65c7602e44ae5))

## [2.61.0](https://github.com/phrase/strings-openapi/compare/cli-v2.60.0...cli-v2.61.0) (2026-04-27)


### Features

* **API:** Add target_locale_ids to jobs create/update ([#1106](https://github.com/phrase/strings-openapi/issues/1106)) ([00140ab](https://github.com/phrase/strings-openapi/commit/00140ab96ff351bec548e4af1f271f3e60087989))


### Bug Fixes

* **CLI:** cache ignored when using --parallel with phrase pull ([#1085](https://github.com/phrase/strings-openapi/issues/1085)) ([2bee38a](https://github.com/phrase/strings-openapi/commit/2bee38ad3a85d4f18a1961f7413cb855493353a4))

## [2.60.0](https://github.com/phrase/strings-openapi/compare/cli-v2.59.0...cli-v2.60.0) (2026-04-14)


### Features

* **API:** Add source_locale_id to job templates create/update ([#1099](https://github.com/phrase/strings-openapi/issues/1099)) ([91be019](https://github.com/phrase/strings-openapi/commit/91be0196e2777e3a9ad1065556ac357f887f04e3))
* **API:** Include user in uploads [SCD-857] ([#1089](https://github.com/phrase/strings-openapi/issues/1089)) ([393f47a](https://github.com/phrase/strings-openapi/commit/393f47a789a526f74d33ca8d3991035872437c43))

## [2.59.0](https://github.com/phrase/strings-openapi/compare/cli-v2.58.0...cli-v2.59.0) (2026-04-08)


### Features

* **CLI:** Support locale_mapping on pull #SCD-863 ([#1080](https://github.com/phrase/strings-openapi/issues/1080)) ([bff02eb](https://github.com/phrase/strings-openapi/commit/bff02ebba05886c17118bde7bf8bf92fef86625b))
* **CLI:** Support locale_mapping on push #SCD-863 ([#1088](https://github.com/phrase/strings-openapi/issues/1088)) ([5f4b5c1](https://github.com/phrase/strings-openapi/commit/5f4b5c11920164de6a06beafcd95771a864cca44))

## [2.58.0](https://github.com/phrase/strings-openapi/compare/cli-v2.57.0...cli-v2.58.0) (2026-04-02)


### Features

* **API:** Add missing project & job params ([#1065](https://github.com/phrase/strings-openapi/issues/1065)) ([0df6013](https://github.com/phrase/strings-openapi/commit/0df6013f919fdb763c15a1192372e1e5dc743a58))
* **API:** Extend exposed project settings ([#1071](https://github.com/phrase/strings-openapi/issues/1071)) ([b93ce3b](https://github.com/phrase/strings-openapi/commit/b93ce3be6194f8e7df2170aa3bab6c6d0578d7ec))
* **API:** RepoSync export: optional branch parameter ([#1050](https://github.com/phrase/strings-openapi/issues/1050)) ([07b3182](https://github.com/phrase/strings-openapi/commit/07b31825bfa648d7c7578c86a31c2dd31583090d))
* **CLI:** add --parallel flag to phrase pull for concurrent downloads ([#1067](https://github.com/phrase/strings-openapi/issues/1067)) ([d93d302](https://github.com/phrase/strings-openapi/commit/d93d3022d067e8b7241809345162cd413ca4e7e4))

## [2.57.0](https://github.com/phrase/strings-openapi/compare/cli-v2.56.0...cli-v2.57.0) (2026-03-30)


### Features

* **CLI:** add --cache flag to phrase pull for conditional requests ([#1066](https://github.com/phrase/strings-openapi/issues/1066)) ([b815b79](https://github.com/phrase/strings-openapi/commit/b815b79506b73d5f58398fe64f3144543f03918c))

## [2.56.0](https://github.com/phrase/strings-openapi/compare/cli-v2.55.2...cli-v2.56.0) (2026-03-13)


### Features

* **API:** Add only_content_updates on translations versions ([#977](https://github.com/phrase/strings-openapi/issues/977)) ([57df730](https://github.com/phrase/strings-openapi/commit/57df730023ee736307b619e366bf9c87d9fe0db2))
* **API:** add pr_branch param to repo-sync export #SCD-594 ([#978](https://github.com/phrase/strings-openapi/issues/978)) ([7c3c19f](https://github.com/phrase/strings-openapi/commit/7c3c19fa6b7254315ce48a1ad420b97d529dbd9a))


### Bug Fixes

* Add repo url to package.json to fix npm publish ([#1058](https://github.com/phrase/strings-openapi/issues/1058)) ([f021f13](https://github.com/phrase/strings-openapi/commit/f021f1305d1f203033a520e8b7e2f92da00b2fd2))

## [2.55.2](https://github.com/phrase/strings-openapi/compare/cli-v2.55.1...cli-v2.55.2) (2026-02-03)


### Bug Fixes

* **CLI:** Fix creating projects from CLI with spaces in their name (SCD-52) ([#1042](https://github.com/phrase/strings-openapi/issues/1042)) ([5949dde](https://github.com/phrase/strings-openapi/commit/5949ddea02d508d5477e1a43572bcbc41d0df96b))

## [2.55.1](https://github.com/phrase/strings-openapi/compare/cli-v2.55.0...cli-v2.55.1) (2026-01-28)


### Bug Fixes

* **CLI:** Allow optional data not to be passed ([#1039](https://github.com/phrase/strings-openapi/issues/1039)) ([cac33b6](https://github.com/phrase/strings-openapi/commit/cac33b6602785fe94707d1045a085aea8164dab1))

## [2.55.0](https://github.com/phrase/strings-openapi/compare/cli-v2.54.3...cli-v2.55.0) (2026-01-28)


### Features

* **API:** Accept branch param in RepoSyncs#import ([#1035](https://github.com/phrase/strings-openapi/issues/1035)) ([fdfd542](https://github.com/phrase/strings-openapi/commit/fdfd54203510f94d546d771e1eeb6f4cc40f9b06))
* **API:** creating upload batches #SCD-687 ([#1022](https://github.com/phrase/strings-openapi/issues/1022)) ([83f5a41](https://github.com/phrase/strings-openapi/commit/83f5a411f1ebc63d26cdce0729093aa517d79b62))
* **CLI:** key cleanup using batches #SCD-687 ([#1036](https://github.com/phrase/strings-openapi/issues/1036)) ([3d8f064](https://github.com/phrase/strings-openapi/commit/3d8f064fe9002047f22e70334e513a6b593d7366))


### Bug Fixes

* remove project from account locales ([#1025](https://github.com/phrase/strings-openapi/issues/1025)) ([06b780f](https://github.com/phrase/strings-openapi/commit/06b780f91d2fe22a22ec821aa18968ed3b50510a))

## [2.54.3](https://github.com/phrase/strings-openapi/compare/cli-v2.54.2...cli-v2.54.3) (2026-01-20)


### Bug Fixes

* **CLI:** Fix bare binary release for Linux ([#1020](https://github.com/phrase/strings-openapi/issues/1020)) ([954efca](https://github.com/phrase/strings-openapi/commit/954efca1d9954d229a3a99eea6dca0f695a1a286))

## [2.54.2](https://github.com/phrase/strings-openapi/compare/cli-v2.54.1...cli-v2.54.2) (2026-01-19)


### Bug Fixes

* **CLI:** Unify asset uploading and release publishing steps ([#1017](https://github.com/phrase/strings-openapi/issues/1017)) ([dfa0c2e](https://github.com/phrase/strings-openapi/commit/dfa0c2e816474c0a6bf82901af3ad4fed7330af8))

## [2.54.1](https://github.com/phrase/strings-openapi/compare/cli-v2.54.0...cli-v2.54.1) (2026-01-19)


### Bug Fixes

* **CLI:** Fix releasing binary files ([#1015](https://github.com/phrase/strings-openapi/issues/1015)) ([0ceac81](https://github.com/phrase/strings-openapi/commit/0ceac813ebee7c4ff6f9fb08aaf45e5b1d348e23))

## [2.54.0](https://github.com/phrase/strings-openapi/compare/cli-v2.53.2...cli-v2.54.0) (2026-01-19)


### Features

* **CLI:** Add macOS binary signing using Apple Distribution certificate [SCD-129] ([#1002](https://github.com/phrase/strings-openapi/issues/1002)) ([f4f06c7](https://github.com/phrase/strings-openapi/commit/f4f06c735c4a7599ee08304a48dfd773af51590e))

## [2.53.2](https://github.com/phrase/strings-openapi/compare/cli-v2.53.1...cli-v2.53.2) (2026-01-16)


### Bug Fixes

* **API:** Add linked_translation to translation type ([#1005](https://github.com/phrase/strings-openapi/issues/1005)) ([b18e64c](https://github.com/phrase/strings-openapi/commit/b18e64c948d40a9e5f996e8fdf6dee07d1812b02))

## [2.53.1](https://github.com/phrase/strings-openapi/compare/cli-v2.53.0...cli-v2.53.1) (2026-01-13)


### Bug Fixes

* **CLI:** Stuck waiting when using push -w -B ([#1003](https://github.com/phrase/strings-openapi/issues/1003)) ([8a1b0f8](https://github.com/phrase/strings-openapi/commit/8a1b0f865bc8e0437fbb2f00aa5a4a7b487aa7d7))

## [2.53.0](https://github.com/phrase/strings-openapi/compare/cli-v2.52.0...cli-v2.53.0) (2026-01-09)


### Features

* **API:** Add missing project flags to project details schema #SCD-141 ([#993](https://github.com/phrase/strings-openapi/issues/993)) ([93fbdd7](https://github.com/phrase/strings-openapi/commit/93fbdd76150ed94374ef888ac92c0c9b626de7c8))


### Bug Fixes

* **API:** drop invalid account locale params ([#992](https://github.com/phrase/strings-openapi/issues/992)) ([87af83c](https://github.com/phrase/strings-openapi/commit/87af83c94fd7e47340b5393847e93a31127abbe8))

## [2.52.0](https://github.com/phrase/strings-openapi/compare/cli-v2.51.0...cli-v2.52.0) (2025-12-11)


### Features

* **API:** Add create comparison endpoint for branches [SCD-549] ([#966](https://github.com/phrase/strings-openapi/issues/966)) ([4099e32](https://github.com/phrase/strings-openapi/commit/4099e32d42744f9d73346077ef30b0f4bd5c849e))

## [2.51.0](https://github.com/phrase/strings-openapi/compare/cli-v2.50.2...cli-v2.51.0) (2025-12-02)


### Features

* **API:** add manual triggering of automations #SCM-953 ([#968](https://github.com/phrase/strings-openapi/issues/968)) ([ebe1c68](https://github.com/phrase/strings-openapi/commit/ebe1c68e472d87ea6c6cd2f76bb421406c30a274))
* **API:** add use_locale_fallback option to download #SCD-620 ([#976](https://github.com/phrase/strings-openapi/issues/976)) ([9266c68](https://github.com/phrase/strings-openapi/commit/9266c680d8717bb736aed83625858f0b3419da54))

## [2.50.2](https://github.com/phrase/strings-openapi/compare/cli-v2.50.1...cli-v2.50.2) (2025-11-10)


### Bug Fixes

* **API:** Add omit_translation_keys to Jobs#show endpoint ([#957](https://github.com/phrase/strings-openapi/issues/957)) ([23ece66](https://github.com/phrase/strings-openapi/commit/23ece66b05fc748a4598ce876cb2954ed1a385cc))

## [2.50.1](https://github.com/phrase/strings-openapi/compare/cli-v2.50.0...cli-v2.50.1) (2025-11-04)


### Bug Fixes

* **CLI:** segfault on pull with branch argument ([#955](https://github.com/phrase/strings-openapi/issues/955)) ([2f33f92](https://github.com/phrase/strings-openapi/commit/2f33f927e1c5bc07a5746802d077295c25c83dee))

## [2.50.0](https://github.com/phrase/strings-openapi/compare/cli-v2.49.0...cli-v2.50.0) (2025-10-27)


### Features

* **API:** Support omit_translation_keys param in Jobs#show ([#944](https://github.com/phrase/strings-openapi/issues/944)) ([690a2ce](https://github.com/phrase/strings-openapi/commit/690a2ce992359e7920367699145d2d4ff3a206fa))

## [2.49.0](https://github.com/phrase/strings-openapi/compare/cli-v2.48.0...cli-v2.49.0) (2025-10-23)


### Features

* **API:** Support source_locale_id param in uploads ([#935](https://github.com/phrase/strings-openapi/issues/935)) ([304a406](https://github.com/phrase/strings-openapi/commit/304a4061aaac8001a3a9e10c5cf985b04c31dab2))

## [2.48.0](https://github.com/phrase/strings-openapi/compare/cli-v2.47.0...cli-v2.48.0) (2025-10-16)


### Features

* List child branches ([#926](https://github.com/phrase/strings-openapi/issues/926)) ([31d3b57](https://github.com/phrase/strings-openapi/commit/31d3b57e0d1381149409b77c3e236b226cde22a1))

## [2.47.0](https://github.com/phrase/strings-openapi/compare/cli-v2.46.0...cli-v2.47.0) (2025-10-01)


### Features

* add branch sync endpoint ([#912](https://github.com/phrase/strings-openapi/issues/912)) ([3293917](https://github.com/phrase/strings-openapi/commit/329391757b3f81574448b1b87506b85bfdeb6761))

## [2.46.0](https://github.com/phrase/strings-openapi/compare/cli-v2.45.0...cli-v2.46.0) (2025-09-30)


### Features

* **API:** Add "reviewed" param for tanslations#update ([#891](https://github.com/phrase/strings-openapi/issues/891)) ([3f77286](https://github.com/phrase/strings-openapi/commit/3f7728669fa68d5911dfca39a9e39c24cd20c0a4))
* **SCM-732:** expose Automation API ([#910](https://github.com/phrase/strings-openapi/issues/910)) ([6eea53d](https://github.com/phrase/strings-openapi/commit/6eea53d06aca8f43623ba90e2e0a8cd6761c9a13))

## [2.45.0](https://github.com/phrase/strings-openapi/compare/cli-v2.44.0...cli-v2.45.0) (2025-08-01)


### Features

* **API:** Add support for `update_custom_metadata` option on upload ([#882](https://github.com/phrase/strings-openapi/issues/882)) ([5b486ea](https://github.com/phrase/strings-openapi/commit/5b486eabf30c84402a8e31911a5ba6fe3b343a89))

## [2.44.0](https://github.com/phrase/strings-openapi/compare/cli-v2.43.0...cli-v2.44.0) (2025-07-24)


### Features

* **API:** Job and job locale annotations #SCD-145 ([#867](https://github.com/phrase/strings-openapi/issues/867)) ([95b6c2a](https://github.com/phrase/strings-openapi/commit/95b6c2a2ab798d01f9bc0d53a22dbf817a5eb0ee))

## [2.43.0](https://github.com/phrase/strings-openapi/compare/cli-v2.42.2...cli-v2.43.0) (2025-07-18)


### Features

* **API:** add updated_since param for downloads ([#858](https://github.com/phrase/strings-openapi/issues/858)) ([db4196b](https://github.com/phrase/strings-openapi/commit/db4196bfb1a45f628577bebb99aad7da1179c241))
* **API:** Add use_ordinal_rules attribute to request body for create/update Keys endpoints ([#868](https://github.com/phrase/strings-openapi/issues/868)) ([29410b5](https://github.com/phrase/strings-openapi/commit/29410b5d4edee9645f449d2d7de53fb953c1f0c2))
* **API:** Add use_ordinal_rules boolean [STRINGS-2273] ([#846](https://github.com/phrase/strings-openapi/issues/846)) ([450ce0c](https://github.com/phrase/strings-openapi/commit/450ce0cce6bb2064758c44b130b39dd5539c2681))

## [2.42.2](https://github.com/phrase/strings-openapi/compare/cli-v2.42.1...cli-v2.42.2) (2025-06-30)


### Bug Fixes

* **CLI:** address additional checks introduced by golang 1.24 ([#856](https://github.com/phrase/strings-openapi/issues/856)) ([6f6e1f5](https://github.com/phrase/strings-openapi/commit/6f6e1f5af5287c92fde059645519af9837cf8e19))

## [2.42.1](https://github.com/phrase/strings-openapi/compare/cli-v2.42.0...cli-v2.42.1) (2025-06-30)


### Bug Fixes

* **CLI:** Fix async download parameters creation #STRINGS-2712 ([#854](https://github.com/phrase/strings-openapi/issues/854)) ([3a264d4](https://github.com/phrase/strings-openapi/commit/3a264d49cf9d09f550b0cc45e6a97a782b7b0adb))

## [2.42.0](https://github.com/phrase/strings-openapi/compare/cli-v2.41.0...cli-v2.42.0) (2025-05-23)


### Features

* **API:** Add omit_statistics param to tags#show ([#834](https://github.com/phrase/strings-openapi/issues/834)) ([2058b18](https://github.com/phrase/strings-openapi/commit/2058b18297133075885ac99770aee2e171811cd6))

## [2.41.0](https://github.com/phrase/strings-openapi/compare/cli-v2.40.0...cli-v2.41.0) (2025-05-16)


### Features

* **API:** Add "verify_mentioned_translations" parameter to uploads ([#830](https://github.com/phrase/strings-openapi/issues/830)) ([f2fdf60](https://github.com/phrase/strings-openapi/commit/f2fdf60dd97c3908293cd457a765dafde603bd9b))
* **API:** Add processed & upload total translations on upload summary ([#824](https://github.com/phrase/strings-openapi/issues/824)) ([081db68](https://github.com/phrase/strings-openapi/commit/081db68d2ffcf5d66a81e07eec0a9572a1f9d633))
* **API:** Translations unreview & batch unreview ([#831](https://github.com/phrase/strings-openapi/issues/831)) ([6a696db](https://github.com/phrase/strings-openapi/commit/6a696db00d80d8acaf5887a08a7a97997566eb8f))

## [2.40.0](https://github.com/phrase/strings-openapi/compare/cli-v2.39.0...cli-v2.40.0) (2025-04-08)


### Features

* **CLI:** Do not save token to config file by default #STRINGS-999 ([#822](https://github.com/phrase/strings-openapi/issues/822)) ([7836701](https://github.com/phrase/strings-openapi/commit/783670117c84357da9157b4e5cdb80fc3d96c820))


### Bug Fixes

* **API:** Remove request body from GET comments ([#817](https://github.com/phrase/strings-openapi/issues/817)) ([2646001](https://github.com/phrase/strings-openapi/commit/264600132e80ac03983e0ae86e99db3d6fb9080d))

## [2.39.0](https://github.com/phrase/strings-openapi/compare/cli-v2.38.0...cli-v2.39.0) (2025-03-06)


### Features

* **CLI:** Support cleanup over multiple sources #STRINGS-1378 ([#810](https://github.com/phrase/strings-openapi/issues/810)) ([e78ab70](https://github.com/phrase/strings-openapi/commit/e78ab704ef451b1be161011204f6d402201408a1))

## [2.38.0](https://github.com/phrase/strings-openapi/compare/cli-v2.37.0...cli-v2.38.0) (2025-03-05)


### Features

* **API:** Include roles in account response ([#811](https://github.com/phrase/strings-openapi/issues/811)) ([dc27ee5](https://github.com/phrase/strings-openapi/commit/dc27ee5117762222b6e1e6abb639f8e00c6a9101))

## [2.37.0](https://github.com/phrase/strings-openapi/compare/cli-v2.36.0...cli-v2.37.0) (2025-02-25)


### Features

* **API:** add updated_since filter to job list #STRINGS-1555 ([#799](https://github.com/phrase/strings-openapi/issues/799)) ([dc9b6ed](https://github.com/phrase/strings-openapi/commit/dc9b6ed12e013231d397820449086c87fea2f8ba))


### Bug Fixes

* **CLI:** Revert viper library version #STRINGS-1487 ([#809](https://github.com/phrase/strings-openapi/issues/809)) ([8b68918](https://github.com/phrase/strings-openapi/commit/8b689182b5e23bf7fee447db9229c5aba0417c7d))

## [2.36.0](https://github.com/phrase/strings-openapi/compare/cli-v2.35.6...cli-v2.36.0) (2025-02-17)


### Features

* **API:** Add locale_ids param to synchronous download endpoint [STRINGS-1492] ([#780](https://github.com/phrase/strings-openapi/issues/780)) ([47186a4](https://github.com/phrase/strings-openapi/commit/47186a44fc8c0b8e466636acf3d49413b1f29f30))
* **API:** Add source last updated at information on job details ([#777](https://github.com/phrase/strings-openapi/issues/777)) ([c9b8423](https://github.com/phrase/strings-openapi/commit/c9b8423766b4138980d0553502b3e18ca524f34e))
* **API:** document tags attribute of an upload #STRINGS-1221 ([#790](https://github.com/phrase/strings-openapi/issues/790)) ([fff505b](https://github.com/phrase/strings-openapi/commit/fff505bdff35a0033fee06e505c42fe794c88562))

## [2.35.6](https://github.com/phrase/strings-openapi/compare/cli-v2.35.5...cli-v2.35.6) (2025-01-29)


### Bug Fixes

* **API:** pass translation_key_ids when removing keys from job ([#771](https://github.com/phrase/strings-openapi/issues/771)) ([f670e27](https://github.com/phrase/strings-openapi/commit/f670e2763b1112fefd1812109b3c09def42b7bd2))
* **cli:** CLI do not exit with 0 on pull when branch does not exist ([#768](https://github.com/phrase/strings-openapi/issues/768)) ([e7d8c43](https://github.com/phrase/strings-openapi/commit/e7d8c435dafec065ed8fb657e8879bf843ee3a48))
* **CLI:** Undo version bump ([#770](https://github.com/phrase/strings-openapi/issues/770)) ([643aba1](https://github.com/phrase/strings-openapi/commit/643aba13c79c6350f7416af3f5a78837bc937055))

## [2.35.5](https://github.com/phrase/strings-openapi/compare/cli-v2.35.4...cli-v2.35.5) (2025-01-06)


### Bug Fixes

* **CLI:** Adjust operationId for quality_performance_score #STRINGS-1104 ([#721](https://github.com/phrase/strings-openapi/issues/721)) ([7aa3b9b](https://github.com/phrase/strings-openapi/commit/7aa3b9b508d1d24a4af7f4977b1a2fead8bfda78))

## [2.35.4](https://github.com/phrase/strings-openapi/compare/cli-v2.35.3...cli-v2.35.4) (2024-12-20)


### Bug Fixes

* **API:** Repo Sync Event errors field type #STRINGS-1074 ([#756](https://github.com/phrase/strings-openapi/issues/756)) ([c7670e0](https://github.com/phrase/strings-openapi/commit/c7670e04810f95359d72ba6346b5f626bfb77b6f))

## [2.35.3](https://github.com/phrase/strings-openapi/compare/cli-v2.35.2...cli-v2.35.3) (2024-12-20)


### Bug Fixes

* **API:** Repo Sync schema fixes #STRINGS-1074 ([#748](https://github.com/phrase/strings-openapi/issues/748)) ([033be10](https://github.com/phrase/strings-openapi/commit/033be1003fe01b5115de1f8ba2336d32b4862bfd))

## [2.35.2](https://github.com/phrase/strings-openapi/compare/cli-v2.35.1...cli-v2.35.2) (2024-12-19)


### Bug Fixes

* **CLI:** Bump go version ([#745](https://github.com/phrase/strings-openapi/issues/745)) ([7210e8a](https://github.com/phrase/strings-openapi/commit/7210e8ae8f9f8cb04bca535658f65e30d1ca4831))

## [2.35.1](https://github.com/phrase/strings-openapi/compare/cli-v2.35.0...cli-v2.35.1) (2024-12-19)


### Bug Fixes

* **CLI:** Bump dependencies' versions ([#742](https://github.com/phrase/strings-openapi/issues/742)) ([d78d620](https://github.com/phrase/strings-openapi/commit/d78d6209eed6bddda05260d81567fcaffd9d637b))

## [2.35.0](https://github.com/phrase/strings-openapi/compare/cli-v2.34.1...cli-2.25.0) (2024-12-18)


### ⚠ BREAKING CHANGES

* Remove old Git sync endpoints. Replaced with new repo sync ([#735](https://github.com/phrase/strings-openapi/issues/735))

### Features

* **API:** Add 'default_encoding' documentation ([#733](https://github.com/phrase/strings-openapi/issues/733)) ([0139c51](https://github.com/phrase/strings-openapi/commit/0139c51da747fbe7bc9929bcf3534aad7f22f39a))
* Remove old Git sync endpoints. Replaced with new repo sync ([#735](https://github.com/phrase/strings-openapi/issues/735)) ([c3bd8ec](https://github.com/phrase/strings-openapi/commit/c3bd8eccaabcfa1b1066ea4438971ac59833af46))


### Bug Fixes

* **API:** Add missing branch parameter to job comment endpoints #STRINGS-988 ([#724](https://github.com/phrase/strings-openapi/issues/724)) ([64d399c](https://github.com/phrase/strings-openapi/commit/64d399ced0980ac2a48366f91110047287a0c590))

## [2.34.1](https://github.com/phrase/strings-openapi/compare/cli-v2.34.0...cli-v2.34.1) (2024-11-27)


### Bug Fixes

* **CLI:** crash when target/params section is empty #STRINGS-921 ([#722](https://github.com/phrase/strings-openapi/issues/722)) ([03032c4](https://github.com/phrase/strings-openapi/commit/03032c43be427a948f7e49cb7b7ff257bcf41821))

## [2.34.0](https://github.com/phrase/strings-openapi/compare/cli-v2.33.1...cli-v2.34.0) (2024-11-25)


### Features

* **API:** Add Pagination header to POST search endpoints [[#457](https://github.com/phrase/strings-openapi/issues/457)] ([#706](https://github.com/phrase/strings-openapi/issues/706)) ([9a79fa3](https://github.com/phrase/strings-openapi/commit/9a79fa31bb3b9d58272fa2f4e82d72d0d44a93a0))
* **API:** autotranslate param in key creation [STRINGS-786] ([#713](https://github.com/phrase/strings-openapi/issues/713)) ([581d0ff](https://github.com/phrase/strings-openapi/commit/581d0ff5f1d06757e5ddd9603b78fc8d435d68ee))
* **CLI:** Support branch in pull config #STRINGS-538 ([#701](https://github.com/phrase/strings-openapi/issues/701)) ([30ae809](https://github.com/phrase/strings-openapi/commit/30ae809b38ead0d0d019362b67a8b604ac15fe5f))


### Bug Fixes

* **API:** Comment creation schema fix #STRINGS-866 ([#718](https://github.com/phrase/strings-openapi/issues/718)) ([e201d13](https://github.com/phrase/strings-openapi/commit/e201d1360c89698dd8d3642cc28f89dd0e50a1fb))

## [2.33.1](https://github.com/phrase/strings-openapi/compare/cli-v2.33.0...cli-v2.33.1) (2024-10-10)


### Bug Fixes

* **cli:** Adapt to formats API fix ([#699](https://github.com/phrase/strings-openapi/issues/699)) ([3363de7](https://github.com/phrase/strings-openapi/commit/3363de7b1f9564dad363932c3964a24b87887e7d))

## [2.33.0](https://github.com/phrase/strings-openapi/compare/cli-v2.32.0...cli-v2.33.0) (2024-10-02)


### Features

* Add translation key prefixes for upload and download ([#687](https://github.com/phrase/strings-openapi/issues/687)) ([9c9c959](https://github.com/phrase/strings-openapi/commit/9c9c959830631bcac8beaf1de30ab31755ac1ee5))


### Bug Fixes

* **API:** Format list is not paginated and authenticated #STRINGS-458 ([#690](https://github.com/phrase/strings-openapi/issues/690)) ([25e90f4](https://github.com/phrase/strings-openapi/commit/25e90f46513e70cf328be80c36ae785cead05851))

## [2.32.0](https://github.com/phrase/strings-openapi/compare/cli-v2.31.1...cli-v2.32.0) (2024-09-09)


### Features

* Add update_translations_on_source_match ([#670](https://github.com/phrase/strings-openapi/issues/670)) ([11003ac](https://github.com/phrase/strings-openapi/commit/11003ace7353bf99893482ca4aa32214abf3e581))

## [2.31.1](https://github.com/phrase/strings-openapi/compare/cli-v2.31.0...cli-v2.31.1) (2024-07-15)


### Bug Fixes

* **CLI:** Pull should not crash on empty files ([#655](https://github.com/phrase/strings-openapi/issues/655)) ([3e3b33c](https://github.com/phrase/strings-openapi/commit/3e3b33cf0e5dd173c2596b23f5a815692f9ee865))

## [2.31.0](https://github.com/phrase/strings-openapi/compare/cli-v2.30.0...cli-v2.31.0) (2024-07-03)


### Features

* **CLI:** Add option for async download [TSI-2515] ([#649](https://github.com/phrase/strings-openapi/issues/649)) ([976353a](https://github.com/phrase/strings-openapi/commit/976353aa639310dd8bad45cc090aff4768b520f1))

## [2.30.0](https://github.com/phrase/strings-openapi/compare/cli-v2.29.0...cli-v2.30.0) (2024-07-02)


### Features

* add repo sync events show endpoint ([#641](https://github.com/phrase/strings-openapi/issues/641)) ([e1d9cfb](https://github.com/phrase/strings-openapi/commit/e1d9cfb23e079fea2d9e5475dff9a4137f1f0154))

## [2.29.0](https://github.com/phrase/strings-openapi/compare/cli-v2.28.1...cli-v2.29.0) (2024-06-25)


### Features

* **API:** Async downloads [TSI-2515] ([#642](https://github.com/phrase/strings-openapi/issues/642)) ([6fcab5d](https://github.com/phrase/strings-openapi/commit/6fcab5d4719f64e8e5dd49c327dc9348b384de4c))

## [2.28.1](https://github.com/phrase/strings-openapi/compare/cli-v2.28.0...cli-v2.28.1) (2024-06-18)


### Bug Fixes

* add app_min_version and app_max_version param to releases ([#633](https://github.com/phrase/strings-openapi/issues/633)) ([b384301](https://github.com/phrase/strings-openapi/commit/b3843012460ace4c1d34c4373e5158595466adcb))

## [2.28.0](https://github.com/phrase/strings-openapi/compare/cli-v2.27.1...cli-v2.28.0) (2024-06-12)


### Features

* **API:** Add OTA Release Triggers API [TSI-2485] ([#622](https://github.com/phrase/strings-openapi/issues/622)) ([8cb91dc](https://github.com/phrase/strings-openapi/commit/8cb91dcce2c19ca700cf9d0713fa74f28ad59434))

## [2.27.1](https://github.com/phrase/strings-openapi/compare/cli-v2.27.0...cli-v2.27.1) (2024-05-31)


### Bug Fixes

* **CLI:** use id instead of repo_sync_id as param ([#618](https://github.com/phrase/strings-openapi/issues/618)) ([7a1a0d9](https://github.com/phrase/strings-openapi/commit/7a1a0d9115262dc7fa3065ee7cc76bec7a381ddb))
* **PHP:** Fix deserializing custom metadata values in key response ([#607](https://github.com/phrase/strings-openapi/issues/607)) ([b6eeeba](https://github.com/phrase/strings-openapi/commit/b6eeeba223e3eabec268a8f3d372afcb6abd09dd))

## [2.27.0](https://github.com/phrase/strings-openapi/compare/cli-v2.26.0...cli-v2.27.0) (2024-04-29)


### Features

* **API:** Add 'update_translation_keys' for Uploads [TSI-2292] ([#578](https://github.com/phrase/strings-openapi/issues/578)) ([4492ec0](https://github.com/phrase/strings-openapi/commit/4492ec0a7c62f9de9ab1c1125071615bddcc26ce))

## [2.26.0](https://github.com/phrase/strings-openapi/compare/cli-v2.25.0...cli-v2.26.0) (2024-04-23)


### Bug Fixes

* add missing required params ([#571](https://github.com/phrase/strings-openapi/issues/571))

### Code Refactoring

* add missing required params ([#571](https://github.com/phrase/strings-openapi/issues/571)) ([d810e9e](https://github.com/phrase/strings-openapi/commit/d810e9ebc767e14ba9e56106de8c5774d9d6d178))

## [2.25.0](https://github.com/phrase/strings-openapi/compare/cli-v2.24.0...cli-v2.25.0) (2024-04-22)


### Features

* Add linked-parent to translation details ([#570](https://github.com/phrase/strings-openapi/issues/570)) ([2c6f432](https://github.com/phrase/strings-openapi/commit/2c6f43253e24b670b71ac810c85dce0759c29403))

## [2.24.0](https://github.com/phrase/strings-openapi/compare/cli-v2.23.2...cli-v2.24.0) (2024-04-17)


### Features

* **API:** Add Repo Sync [TSI-1923] ([#569](https://github.com/phrase/strings-openapi/issues/569)) ([0bd1756](https://github.com/phrase/strings-openapi/commit/0bd17562018cb045ff41cc1ff5008b9419a0ed12))

## [2.23.2](https://github.com/phrase/strings-openapi/compare/cli-v2.23.1...cli-v2.23.2) (2024-04-10)


### Bug Fixes

* **CLI:** Update protobuf library ([#567](https://github.com/phrase/strings-openapi/issues/567)) ([a19bb4b](https://github.com/phrase/strings-openapi/commit/a19bb4ba90a994d32e55206bcde4eba72d2eec6a))

## [2.23.1](https://github.com/phrase/strings-openapi/compare/cli-v2.23.0...cli-v2.23.1) (2024-04-04)


### Bug Fixes

* (API) Add mandatory params to linked keys endpoints ([#564](https://github.com/phrase/strings-openapi/issues/564)) ([08d9846](https://github.com/phrase/strings-openapi/commit/08d9846bc224d349e2ade9abf28d733afb1e8be3))

## [2.23.0](https://github.com/phrase/strings-openapi/compare/cli-v2.22.0...cli-v2.23.0) (2024-04-03)


### Features

* **API:** add Linked Keys endpoints ([#555](https://github.com/phrase/strings-openapi/issues/555)) ([4935dac](https://github.com/phrase/strings-openapi/commit/4935dac58c787eaade2f1f65ce649f466b5e3a60))

## [2.22.0](https://github.com/phrase/strings-openapi/compare/cli-v2.21.2...cli-v2.22.0) (2024-02-08)


### Features

* add query param for properties ([#542](https://github.com/phrase/strings-openapi/issues/542)) ([b4e12d0](https://github.com/phrase/strings-openapi/commit/b4e12d04fd2916351f9201e1e6de504143ecc9aa))

## [2.21.2](https://github.com/phrase/strings-openapi/compare/cli-v2.21.1...cli-v2.21.2) (2024-02-05)


### Bug Fixes

* **API:** allow nullable value for job's due_date ([#534](https://github.com/phrase/strings-openapi/issues/534)) ([38b51b5](https://github.com/phrase/strings-openapi/commit/38b51b51095394f8ce769873140038abba628514))

## [2.21.1](https://github.com/phrase/strings-openapi/compare/cli-v2.21.0...cli-v2.21.1) (2024-02-01)


### Bug Fixes

* **API:** Adjust documentation of QPS endpoint ([#525](https://github.com/phrase/strings-openapi/issues/525)) ([4b4f1ac](https://github.com/phrase/strings-openapi/commit/4b4f1acf28fbd13b3d16c37162cdccfa05c38ffa))

## [2.21.0](https://github.com/phrase/strings-openapi/compare/cli-v2.20.0...cli-v2.21.0) (2024-01-17)


### Features

* **api:** Add QPS endpoint and documentation ([#521](https://github.com/phrase/strings-openapi/issues/521)) ([d22c558](https://github.com/phrase/strings-openapi/commit/d22c558adfbb7fcd13759e388c038744914e42fa))

## [2.20.0](https://github.com/phrase/strings-openapi/compare/cli-v2.19.3...cli-v2.20.0) (2024-01-10)


### Features

* **CLI:** Optional cleanup after push [TSI-2234] ([#518](https://github.com/phrase/strings-openapi/issues/518)) ([f3730a1](https://github.com/phrase/strings-openapi/commit/f3730a1ab8e1377aa5f4f2793b0bd72c3dab1664))

## [2.19.3](https://github.com/phrase/strings-openapi/compare/cli-v2.19.2...cli-v2.19.3) (2024-01-02)


### Bug Fixes

* **CLI:** retrigger release for GO ([fca7edb](https://github.com/phrase/strings-openapi/commit/fca7edb2bfecaeb2ed92c5f50acb8d820ef94cb0))
* **GO:** fix type mismatch error ([fca7edb](https://github.com/phrase/strings-openapi/commit/fca7edb2bfecaeb2ed92c5f50acb8d820ef94cb0))
* **GO:** fix type mismatch for nested args ([#515](https://github.com/phrase/strings-openapi/issues/515)) ([fca7edb](https://github.com/phrase/strings-openapi/commit/fca7edb2bfecaeb2ed92c5f50acb8d820ef94cb0))

## [2.19.2](https://github.com/phrase/strings-openapi/compare/cli-v2.19.1...cli-v2.19.2) (2024-01-02)


### Bug Fixes

* **API:** Create Custom Metadata endpoint fix [TSI-2222] ([#499](https://github.com/phrase/strings-openapi/issues/499)) ([ce2ed94](https://github.com/phrase/strings-openapi/commit/ce2ed9488e111fb5d9bc3810a78c47d23553c8b7))

## [2.19.1](https://github.com/phrase/strings-openapi/compare/cli-v2.19.0...cli-v2.19.1) (2023-12-21)


### Bug Fixes

* **CLI:** trigger new release ([#508](https://github.com/phrase/strings-openapi/issues/508)) ([162eae3](https://github.com/phrase/strings-openapi/commit/162eae3d941684e3708091ec7aeee816ca06e3d5))

## [2.19.0](https://github.com/phrase/strings-openapi/compare/cli-v2.18.0...cli-v2.19.0) (2023-12-15)


### Features

* **CLI:** Improve push error display [TSI-1736] ([#491](https://github.com/phrase/strings-openapi/issues/491)) ([555c017](https://github.com/phrase/strings-openapi/commit/555c01712eec53aaf25fbe075359c8411a64eb7c))

## [2.18.0](https://github.com/phrase/strings-openapi/compare/cli-v2.17.0...cli-v2.18.0) (2023-12-14)


### Features

* **CLI:** On push, print upload URL [TSI-1735] ([#485](https://github.com/phrase/strings-openapi/issues/485)) ([cbdc8ed](https://github.com/phrase/strings-openapi/commit/cbdc8ed12217cb775d41faa662b9890050ad5a4e))

## [2.17.0](https://github.com/phrase/strings-openapi/compare/cli-v2.16.0...cli-v2.17.0) (2023-12-13)


### Features

* **API:** add Custom Metadata endpoints ([#474](https://github.com/phrase/strings-openapi/issues/474)) ([d407d8b](https://github.com/phrase/strings-openapi/commit/d407d8be5ccddec1afde14a12804a7a616f77d7a))
* **API:** Add custom_metadata_filters param to locale download endpoint [TSI-2174] ([#478](https://github.com/phrase/strings-openapi/issues/478)) ([3623478](https://github.com/phrase/strings-openapi/commit/3623478fc1518b457ab018b5630a693081637d6e))
* **API:** Add url field to uploads ([#481](https://github.com/phrase/strings-openapi/issues/481)) ([7332a84](https://github.com/phrase/strings-openapi/commit/7332a84f9958346f2fb28dee4b0353519ef466d5))


### Bug Fixes

* **CLI:** fix required parameter handling ([#488](https://github.com/phrase/strings-openapi/issues/488)) ([3d0412d](https://github.com/phrase/strings-openapi/commit/3d0412df3c40b19cf8b12d5105e730990fd137b5))

## [2.16.0](https://github.com/phrase/strings-openapi/compare/cli-v2.15.0...cli-v2.16.0) (2023-11-28)


### Features

* Add reports locales endpoint to API [TSS-2439] ([#465](https://github.com/phrase/strings-openapi/issues/465)) ([e03aa9f](https://github.com/phrase/strings-openapi/commit/e03aa9f49f031517b36db715fe70e8e0b65a438b))

## [2.15.0](https://github.com/phrase/strings-openapi/compare/cli-v2.14.0...cli-v2.15.0) (2023-11-03)


### Features

* [TSI-2083] enable format_options argument for java-client   ([#426](https://github.com/phrase/strings-openapi/issues/426)) ([faa8cb3](https://github.com/phrase/strings-openapi/commit/faa8cb353ba9f1030b9f7cfd46b894b4d6d26e70))
* **CLI:** On pull error, print the API response ([#463](https://github.com/phrase/strings-openapi/issues/463)) ([b0b6ed1](https://github.com/phrase/strings-openapi/commit/b0b6ed1b928f2c64fb618de76d88742e5f0cee8c))
* Update openapi-generator to v7 ([#418](https://github.com/phrase/strings-openapi/issues/418)) ([524626f](https://github.com/phrase/strings-openapi/commit/524626f5e914bfef6025d0e1c2cbc7a728d08f56))

## [2.14.0](https://github.com/phrase/strings-openapi/compare/cli-v2.13.0...cli-v2.14.0) (2023-10-23)


### Features

* **API:** Add order param to comment list endpoints ([#441](https://github.com/phrase/strings-openapi/issues/441)) ([441c9c4](https://github.com/phrase/strings-openapi/commit/441c9c46169f8c5ac4e71ade09a95dab136314ef))

## [2.13.0](https://github.com/phrase/strings-openapi/compare/cli-v2.12.0...cli-v2.13.0) (2023-10-13)


### Features

* **API:** Implement figma attachments endpoints ([#415](https://github.com/phrase/strings-openapi/issues/415)) ([970e612](https://github.com/phrase/strings-openapi/commit/970e612fda620ca882a221ef541036b8d200b675))

## [2.12.0](https://github.com/phrase/strings-openapi/compare/cli-v2.11.0...cli-v2.12.0) (2023-09-14)


### Features

* **CLI:** use phrase-go v2.14 ([#413](https://github.com/phrase/strings-openapi/issues/413)) ([bf96057](https://github.com/phrase/strings-openapi/commit/bf96057e8e0fffde405a65df5e2c993696080c58))
* Optionally tag only affected keys on upload [TSI-2041] ([#412](https://github.com/phrase/strings-openapi/issues/412)) ([e8f958e](https://github.com/phrase/strings-openapi/commit/e8f958e91469c2542f44ab68469c933688958383))
* **TSI-1946:** Add reviewed_at to translations ([#396](https://github.com/phrase/strings-openapi/issues/396)) ([3e663d9](https://github.com/phrase/strings-openapi/commit/3e663d971a99a816f0165dd6653a9a1e8a87c95e))

## [2.11.0](https://github.com/phrase/strings-openapi/compare/cli-v2.10.0...cli-v2.11.0) (2023-08-28)


### Features

* **API:** Document new query parameters ([#393](https://github.com/phrase/strings-openapi/issues/393)) ([770515a](https://github.com/phrase/strings-openapi/commit/770515a9628122955bb3919405babf9392684eb9))

## [2.10.0](https://github.com/phrase/strings-openapi/compare/cli-v2.9.1...cli-v2.10.0) (2023-08-24)


### Features

* **API:** Introduce comment replies endpoints ([#383](https://github.com/phrase/strings-openapi/issues/383)) ([71351ac](https://github.com/phrase/strings-openapi/commit/71351ac285f4f49976092e176c77b09f3485eb65))

## [2.9.1](https://github.com/phrase/strings-openapi/compare/cli-v2.9.0...cli-v2.9.1) (2023-08-24)


### Bug Fixes

* **cli:** Bump go library version ([#384](https://github.com/phrase/strings-openapi/issues/384)) ([ab2f655](https://github.com/phrase/strings-openapi/commit/ab2f6556184bc7171c00c3f1b81908aec0e57a04))

## [2.9.0](https://github.com/phrase/strings-openapi/compare/cli-v2.8.4...cli-v2.9.0) (2023-08-22)


### Features

* **TSE-950:** Document comment_reactions endpoints ([#380](https://github.com/phrase/strings-openapi/issues/380)) ([f230244](https://github.com/phrase/strings-openapi/commit/f230244e6e9c069b18edc4c35dd5e290fd14793b))

## [2.8.4](https://github.com/phrase/strings-openapi/compare/cli-v2.8.3...cli-v2.8.4) (2023-07-31)


### Bug Fixes

* **schemas:** Fix gitlab_sync type mismatch ([#373](https://github.com/phrase/strings-openapi/issues/373)) ([1cb1f65](https://github.com/phrase/strings-openapi/commit/1cb1f650598c68afee6e2cd7c3c4ede1484aba35))

## [2.8.3](https://github.com/phrase/strings-openapi/compare/cli-v2.8.2...cli-v2.8.3) (2023-07-28)


### Bug Fixes

* Fix gitlab_sync history status type mismatch ([#363](https://github.com/phrase/strings-openapi/issues/363)) ([ebcaa4e](https://github.com/phrase/strings-openapi/commit/ebcaa4e5dfcb2f73559a56c78b0f2512ca798375))
