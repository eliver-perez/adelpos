# Origen de los archivos del contrato de ADEL POS Cloud

Los archivos de `contracts/nube/v1/` y la guía `docs/nube/INTEGRACION.md` son **copias exactas, de solo lectura**, del
repositorio de ADEL POS Cloud. **No se editan, no se formatean y no se regeneran** en AD-EL POS: si algo no coincide
con la integración, el error está en la integración o se propone una versión nueva del contrato. Las rutas copiadas
están en `.prettierignore` y `.editorconfig` para que ninguna herramienta las toque.

- **Repositorio**: `https://github.com/eliver-perez/adelpos-cloud`
- **Etiqueta**: `v1.0.0` (objeto de la etiqueta `a2ae0a33fe2a387890fee3a4366c100d2db7b679`)
- **Commit**: `1c2b66fc87bd44b5f23b5f422a1fe62870d7e6d8` («Etapa 2, cierre: contrato v1 definitivo (1.0.0)»)
- **Copiado**: 07/12/2026, en la etapa N1.
- **Origen de cada archivo**: `contracts/v1/…` del repositorio pasa a `contracts/nube/v1/…`, y
  `docs/INTEGRACION_ADEL_POS.md` pasa a `docs/nube/INTEGRACION.md`.
- **Contrato**: versión `1.0.0`, SHA-256 `ea3f29541c81f5d70553d312bf70275ad1138119495ef0164a5c599473ac4417`.

Los enlaces de la guía a `../contracts/v1/…` y a `referencia/…` son los del repositorio de origen; en AD-EL POS el
contrato está en [`contracts/nube/v1/`](v1/README.md).

Para comprobar las copias:

```sh
sed -n 's/^| `\([^`]*\)` *| *[0-9]* *| `\([0-9a-f]\{64\}\)` *|$/\2  \1/p' contracts/nube/ORIGEN.md | shasum -a 256 -c
```

La implementación de referencia se prueba igual que en el repositorio de origen:

```sh
env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -C contracts/nube/v1/reference ./...
```

## SHA-256 de cada archivo copiado

| Archivo                                                                   | Bytes  | SHA-256                                                            |
| ------------------------------------------------------------------------- | ------ | ------------------------------------------------------------------ |
| `contracts/nube/v1/CAMBIOS.md`                                            | 24628  | `8f9ca0a2d5c2e826accd12a9a6e837c82bf62afc7b9087a170fc244fe5030426` |
| `contracts/nube/v1/CONTRATO_NUBE_ADEL_POS.md`                             | 113996 | `ea3f29541c81f5d70553d312bf70275ad1138119495ef0164a5c599473ac4417` |
| `contracts/nube/v1/README.md`                                             | 8417   | `dc3b51e8be976db96dcd48d951246d84f30b974da9adef64354464e2b977fa50` |
| `contracts/nube/v1/fixtures/vectors.json`                                 | 524448 | `845886a83a0e35d2bc0659a55f62e8ec6b97c9c425d7a24533b2d7a0267c8f5c` |
| `contracts/nube/v1/generate-fixtures/cases.go`                            | 36291  | `f113ef8bed3217cc557472ab27b369adaac81b8e7bc1d55e6f285ef5eb81f160` |
| `contracts/nube/v1/generate-fixtures/examples.go`                         | 25681  | `53d4a2d7babb0f0a6542e59dfe3c42756535c6628c0d071b4ddef849bce5d466` |
| `contracts/nube/v1/generate-fixtures/go.mod`                              | 159    | `9320fa39fcbb9c10bd71a6749a0d7bd743f5ce5444157028d1d6da48397154eb` |
| `contracts/nube/v1/generate-fixtures/identities.go`                       | 5669   | `2edd35edcd0bfc7ff0c1638b6d3a3fa7ca65ac2b7c9fe65fdfedf5655ed9db20` |
| `contracts/nube/v1/generate-fixtures/jsonout.go`                          | 4053   | `724b5dd6dbe25f9d9ea38ab478e21be3e3ecf2abb480bf685d39f84cedfc3a9d` |
| `contracts/nube/v1/generate-fixtures/main.go`                             | 6594   | `5e01bb36a37d19b4d26cd12ee50d0906d9468b7f5da7cce7dde54220d6737e42` |
| `contracts/nube/v1/generate-fixtures/scenarios.go`                        | 70665  | `b42899cbf92853c30b871cd83331c494442977c314b733b45f0012031ae1914a` |
| `contracts/nube/v1/generate-fixtures/signatures.go`                       | 19823  | `2128f76fbc7149bcf6ad7fd7885f8d8a7f04c589807ed38a3f0ebad9a2d3ed8a` |
| `contracts/nube/v1/openapi.yaml`                                          | 61544  | `0b535fbc9eadaa1a73f629d5f112424eee4b152eb43a57b892b6489cc04e1253` |
| `contracts/nube/v1/reference/batch.go`                                    | 14839  | `dd06ba43552513a2c478e3f854a2795ab21ac0361f7a1c1fbb475f4129cffbbd` |
| `contracts/nube/v1/reference/client.go`                                   | 18849  | `d94b233dab4fd4c87520956d1bbf85a83bd0aa6816da064fb1938ae86bcd3380` |
| `contracts/nube/v1/reference/client_test.go`                              | 4743   | `bfecc7888866bb3d1e266a23dc9895914c776658c5bb7c22b9f6e99f3c1c4c46` |
| `contracts/nube/v1/reference/clock.go`                                    | 1081   | `17fdb85e5cb8d16eddc818ac8844c5e1c58c30b350d4367109218be2d387cb0b` |
| `contracts/nube/v1/reference/contract_doc_test.go`                        | 11555  | `8adabdcbb9d4df4539188dc6f851ceca6e3dd07680afefa99960d20972ca8a4a` |
| `contracts/nube/v1/reference/decimal.go`                                  | 2225   | `16ddea539a7f6ad005a7c44541ae9afe7ce8593bb3a03e6cd98efc97a8864c27` |
| `contracts/nube/v1/reference/doc.go`                                      | 1128   | `13a5d4974ad8973a8cf41acb9cdd97ad5b34ad9ecbc7c42306693fbf9d09a494` |
| `contracts/nube/v1/reference/encoding.go`                                 | 5471   | `e5bd563f9b988878d31a56a55fa4d74998e86a597ba474c2faa7d25333db8633` |
| `contracts/nube/v1/reference/errors.go`                                   | 9536   | `07864d2d0635d89e90e7e04fff41f7c0b47c8b87e8aef47c2da76c9860b8ed7d` |
| `contracts/nube/v1/reference/go.mod`                                      | 47     | `8ea590de84765f7164da3dbb4f8c06f30e1b980c3b9b887ba13c4a08cf0b9d63` |
| `contracts/nube/v1/reference/linkcode.go`                                 | 3749   | `b6fc278b98a6f40f634ca23ebabcc1df6546852d159710511627ad3c721c870f` |
| `contracts/nube/v1/reference/messages.go`                                 | 4987   | `a59f253c85c627b9bc591c36951acb5d3fb805dc3af8acb0134316f867df125f` |
| `contracts/nube/v1/reference/records.go`                                  | 27362  | `0e6aa4bd1550efd3c7dfd3cfe7b3c673aaf48edd9308fb2b42a74b4292226d15` |
| `contracts/nube/v1/reference/recordtypes_gen.go`                          | 56877  | `50624b1b7e23467bfc7d47cd112873b131747ed68b8da641110796d2680aa134` |
| `contracts/nube/v1/reference/sample.go`                                   | 2152   | `e8c3a6f8c7287c70ca85d9978c043ad62d522507b4b1a4fbb1081b7ab26cb1fb` |
| `contracts/nube/v1/reference/schemas_test.go`                             | 7010   | `5406d0da644975fb5eb52078b2f0b468f8fc4c5b6787842179cb642ac665f67e` |
| `contracts/nube/v1/reference/vectors_test.go`                             | 29213  | `974445f311b76d23bfb0a87b7b0c2b1e79dfaff36a7150024b8746ef64f55933` |
| `contracts/nube/v1/schemas/annex-columns.json`                            | 90146  | `28e88f50a6fb28cd10c297dc1e79720c922994246e0d19f08f2d1dae0c2a470d` |
| `contracts/nube/v1/schemas/batch.schema.json`                             | 6618   | `25ebc0788cfa9240be7459a27b4284de85d08f66584442998a327d710c6d0855` |
| `contracts/nube/v1/schemas/error.schema.json`                             | 15490  | `0955ee72ab113f4e50c34047ff8a4a86dca3297719bcb6a740b2a63a30c240e7` |
| `contracts/nube/v1/schemas/record-types.json`                             | 109231 | `4be97a1310b16ccaa6e9d3f70ecd7ecbfc692ee62f9effd643bc86ea4db69f6f` |
| `contracts/nube/v1/schemas/record.schema.json`                            | 555    | `00089733ed4d8ea8b7151af7e61d4de033883828acfd063084392862fc5865db` |
| `contracts/nube/v1/schemas/records/account_adjustment_voids.schema.json`  | 2253   | `858f70cc9056e30999e793eb062429428b442da14a5fc96abfec5edb6d8a03a0` |
| `contracts/nube/v1/schemas/records/account_adjustments.schema.json`       | 3606   | `59f9e2b807efad3e962cfed3ce106d626114de499a6c8f85205de9c718d2bab1` |
| `contracts/nube/v1/schemas/records/account_cancel_reasons.schema.json`    | 2370   | `aa7edfe78198268064546ee1bc6d1744b15685fca0b6b1f1f4b39041dd269093` |
| `contracts/nube/v1/schemas/records/account_cancellations.schema.json`     | 3273   | `abbc943667594228a7048e48b61307d99df348b591fd9b1cf8a54507ceed901d` |
| `contracts/nube/v1/schemas/records/cash_closure_comments.schema.json`     | 2234   | `81103c80fe05e6751398b3e8e8edb060d5baf5137ff1c65f8ac768e4c969b406` |
| `contracts/nube/v1/schemas/records/cash_expense_categories.schema.json`   | 1916   | `0f1d6cf292b3195fe97e8aeb5ffb164bbd32d0af3619a66da7d2d764263c1a05` |
| `contracts/nube/v1/schemas/records/cash_movements.schema.json`            | 4955   | `1b94c85b46e82f482de1a7348ec6821f98671f40f125b758f4db3b27dfbf40df` |
| `contracts/nube/v1/schemas/records/cash_operations.schema.json`           | 4196   | `f82bdd85106a603367c3b2655ecdef6688228f9148efa0ea02fc12e97b02afba` |
| `contracts/nube/v1/schemas/records/cash_shift_closures.schema.json`       | 4024   | `7b19df46a3755cf9eb9dc0258367df403f1d9b52ec5ca7925b76e07e3fdba73d` |
| `contracts/nube/v1/schemas/records/cash_shift_reports.schema.json`        | 3080   | `27cf9409007a8f62cc3eb238575a4a579ef51a0d1783dca366ee22cf979c2cf0` |
| `contracts/nube/v1/schemas/records/cash_shifts.schema.json`               | 4893   | `1425cee35ebafdc6140cf85b7112bb4ff7149ee8c8ff778e966aba80ca7baa59` |
| `contracts/nube/v1/schemas/records/catalog_categories.schema.json`        | 2006   | `2a6395fa44b91fb5555a50d38b8d376be7a9ec9aa0707ae8809faa7b6042566c` |
| `contracts/nube/v1/schemas/records/catalog_price_lists.schema.json`       | 1845   | `ebee882fca22710b9d94af89cfd5925350aa4884c5b8473ef8749a92359b7262` |
| `contracts/nube/v1/schemas/records/catalog_products.schema.json`          | 3671   | `f87e00ca3fccc8e7ec3e7d3866a2e57c6121f6a3bfa6598112ca98780fbde65c` |
| `contracts/nube/v1/schemas/records/catalog_variants.schema.json`          | 1883   | `57d85ff08af4ea436ca335f0fa87d14387a519e156038fcda798a0b0dcaad3e4` |
| `contracts/nube/v1/schemas/records/devices.schema.json`                   | 1936   | `9b9f76dfad71d9f46ab4c474491b04d332466918e080c59653f0cc8cbaf27175` |
| `contracts/nube/v1/schemas/records/discount_reasons.schema.json`          | 2233   | `ff61ffbb2894f819a8f580f579c301da603a000076994141b43a09dd5eb083d1` |
| `contracts/nube/v1/schemas/records/establishment.schema.json`             | 1870   | `ef66e32451e4de3fa82bee7298da12448348b7afb4eb90d1702d85093af9f845` |
| `contracts/nube/v1/schemas/records/establishment_features.schema.json`    | 1817   | `f01ed15af50db9c3e8f8ded161b1a3f1da58af5ec6d87b1827904385929efe4d` |
| `contracts/nube/v1/schemas/records/inventory_categories.schema.json`      | 2124   | `6174ad35369031bfe4c9dbd323f8f0540be76abf04e931d227751979a67cdfe1` |
| `contracts/nube/v1/schemas/records/inventory_items.schema.json`           | 3460   | `2478a50305662816208ac22d6212c391195ce5cf0dbdc0a00d106a2dbcba3ecd` |
| `contracts/nube/v1/schemas/records/inventory_settings.schema.json`        | 1670   | `6245564059425740528d11531795198175251a24df5656df2ba01a615c5a72e2` |
| `contracts/nube/v1/schemas/records/inventory_stock.schema.json`           | 1796   | `e5b7f44683697a40ed69eaae7043935b2de2b1c2a84a577a7a7693266facbce6` |
| `contracts/nube/v1/schemas/records/inventory_stock_levels.schema.json`    | 2315   | `b764c41ed1ea062f71b3d42cf15e83660ca78b3331f2bca7f30a8e9f1b6b7ea2` |
| `contracts/nube/v1/schemas/records/inventory_units.schema.json`           | 2173   | `818b79678c04a4ac262fcbe3cc9d3bfc5bb735db562c21877f0e2a421ae7e483` |
| `contracts/nube/v1/schemas/records/inventory_warehouses.schema.json`      | 1941   | `1effefc2fc70fefbea9d47f88147361152dcc1a228d6c76f51829905537ac002` |
| `contracts/nube/v1/schemas/records/ledger_checkpoint.schema.json`         | 2524   | `e565062a30d1842dfbabd20f9eea3d6c89cd00223d660339613a6a16c31b4436` |
| `contracts/nube/v1/schemas/records/legacy_cancellations.schema.json`      | 2204   | `9a168b370f04a524097ac055b3d31a4676f0976a9498ffa9253f98aa54c169c0` |
| `contracts/nube/v1/schemas/records/legacy_cash_expenses.schema.json`      | 2469   | `14e35656192add9c26f5e91e5430b9397d12af04db0c56ff64d357d6f5441ea9` |
| `contracts/nube/v1/schemas/records/legacy_cash_shifts.schema.json`        | 3988   | `e9b691f2cb49d71c535af0cb998188bf0763bd6b85e1978810d370efbd615a00` |
| `contracts/nube/v1/schemas/records/legacy_cash_withdrawals.schema.json`   | 2577   | `562611132a06ba358be48ef44ac235438f8afe610c739fbf6287972c10f225e2` |
| `contracts/nube/v1/schemas/records/legacy_discounts.schema.json`          | 2184   | `6aec5f2a74757df68e486b8cacb0436dc30e5ffabf6a5b41f0fc4cdf20f16043` |
| `contracts/nube/v1/schemas/records/legacy_import_batches.schema.json`     | 3319   | `e11e16a08b06a62beb7e641e576d69d794d1aa85106ce4adf2b888f96b45db94` |
| `contracts/nube/v1/schemas/records/legacy_line_complements.schema.json`   | 3237   | `aab2b33db7d6d22a0681652790c8e6bdb688bf2f3281183e756b282be78178f3` |
| `contracts/nube/v1/schemas/records/legacy_payments.schema.json`           | 3166   | `5c4293c960104eb16a4640205dd5b893798b5f3b8dce6e7304f3b267ff33f066` |
| `contracts/nube/v1/schemas/records/legacy_quantity_changes.schema.json`   | 2673   | `79e92cfea3bf8e698deb7b3b5003425a66651dcb06d2156deaa01abc19211875` |
| `contracts/nube/v1/schemas/records/legacy_sale_lines.schema.json`         | 4534   | `cb8995444a548bf9241139333ad91b9136f5f119d39de6e547a2d41edca0a30d` |
| `contracts/nube/v1/schemas/records/legacy_sales.schema.json`              | 6865   | `6c384a69e76aafff52b32e4bed67dbfe2f9708e131d56a45f8dad7793814061d` |
| `contracts/nube/v1/schemas/records/legacy_sales_recognitions.schema.json` | 6341   | `ebe9355cb10cd6bce0d5b28ea704e4517f57f1920ec588fd76d55ad0b83b2a80` |
| `contracts/nube/v1/schemas/records/open_accounts.schema.json`             | 4908   | `6170b702150d3c5509f768ba79e5c3478d6ce8778f51da19ed82785713e7c3cb` |
| `contracts/nube/v1/schemas/records/payment_authorizations.schema.json`    | 2588   | `73a3b637d2fb1d4d003ed44f699269a9f59310f79cb65bc8f0fe50b028d0ced4` |
| `contracts/nube/v1/schemas/records/payment_methods.schema.json`           | 2672   | `4913f255f0253c121fc2edc1fb9e6f4cb5b779bd098d417f0fd9158fcc424d3d` |
| `contracts/nube/v1/schemas/records/payment_refunds.schema.json`           | 3991   | `30b30a946f7f63e4fbd83f933ef75583910741021565f760064b627d706ec997` |
| `contracts/nube/v1/schemas/records/payment_settings.schema.json`          | 2235   | `85d8b8c71e2df4f42f02a0bcfaee054b9360cfa3a6224d97c798c0c19e42ccc1` |
| `contracts/nube/v1/schemas/records/payments.schema.json`                  | 4585   | `58328d9fc725d4205bd278b511f5104814e0d080059b8e80e95c0f9737c2d56f` |
| `contracts/nube/v1/schemas/records/registers.schema.json`                 | 1631   | `0064ca3767646a4c42cb4999cfbb5e81bc3003fff063ed1380b6b360195aa5ea` |
| `contracts/nube/v1/schemas/records/restaurant_accounts.schema.json`       | 4206   | `e65663a3fd39a77ada04d2a83a82ea2ab4b3c6e23525fd96d188d92a184ecad8` |
| `contracts/nube/v1/schemas/records/restaurant_areas.schema.json`          | 1984   | `6f0443a12c435cbbb0ce0c1c60a6f84997d0d5685da067374e00a47fd4bc256b` |
| `contracts/nube/v1/schemas/records/restaurant_item_versions.schema.json`  | 2047   | `07b8a00ae589697f09d7db8377bca0bca38ba7455e301c017fd8219f8b41ae1b` |
| `contracts/nube/v1/schemas/records/restaurant_tables.schema.json`         | 2151   | `73edf08f06ce77940a1c9ee8a9e0e0c365b55e4da9eb6572b0f41b9757eef89b` |
| `contracts/nube/v1/schemas/records/roles.schema.json`                     | 1307   | `c7dfbab390b6b24bb1670460998dd447b0794d536333d5a5050710dfbb6638e2` |
| `contracts/nube/v1/schemas/records/sales_recognitions.schema.json`        | 9326   | `61f6b74e499325f9dea847d70d91ce17a27732648b2178c8373a403d491de755` |
| `contracts/nube/v1/schemas/records/takeaway_deliveries.schema.json`       | 1979   | `0574319a03acc585ada326af4ae68cf9bf0f79c2c9a6e5fdaca0b226905f1225` |
| `contracts/nube/v1/schemas/records/unit_cancellation.schema.json`         | 5257   | `ef29801caae852f2f44f6cb18225fb032ae06f7f246b25942175991aeffcc2dc` |
| `contracts/nube/v1/schemas/records/users.schema.json`                     | 2170   | `280c9c3bd4b56392f38b74c30e676dffb7a8a319fdfeaae8eebc40246717a7d9` |
| `contracts/nube/v1/schemas/requests.schema.json`                          | 5845   | `353c4a3babeeff657a5a3c8354004711fb887ea85a060e515d24a661495a833c` |
| `contracts/nube/v1/schemas/responses.schema.json`                         | 18630  | `b57cc68c8c1d639a0f70c320aac98ded60cfcb27111d9b70dcf0372a75ad669b` |
| `docs/nube/INTEGRACION.md`                                                | 90105  | `f78273c875876964cd5d9b4aeac297b68d436e0531d290f733a09ec29b0d3ef3` |
