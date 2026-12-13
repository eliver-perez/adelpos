# Origen de los archivos del contrato de ADEL POS Cloud

Los archivos de `contracts/nube/v1/` y la guía `docs/nube/INTEGRACION.md` son **copias exactas, de solo lectura**, del
repositorio de ADEL POS Cloud. **No se editan, no se formatean y no se regeneran** en AD-EL POS: si algo no coincide
con la integración, el error está en la integración o se propone una versión nueva del contrato. Las rutas copiadas
están en `.prettierignore` y `.editorconfig` para que ninguna herramienta las toque.

- **Repositorio**: `https://github.com/eliver-perez/adelpos-cloud`
- **Etiqueta**: `v1.1.1` (objeto de la etiqueta `032b8042e3ed502583f8f8ebadc5320d1c70f050`)
- **Commit**: `be5509b94830fe3e7134178f4a92ca1e2641e2e6` («Contrato v1.1.1: el identificador de la sucursal en la conexión
  automática»)
- **Copiado**: 13/12/2026, en la etapa N3.1 (la copia anterior, `v1.1.0` del 12/12/2026 en la etapa N3, quedó
  reemplazada completa: cambiaron 12 archivos de `contracts/v1/` y la guía; ninguno se agregó ni se borró; solo agregan
  `branch_id`, `expected_branch_id` y `branch_mismatch`, y los mensajes firmados y `auto_link_proofs` no cambian). La
  etiqueta `v1.1.0` sigue en `01a39b761fea6fea00285164991a99ab4fc1b784`.
- **Origen de cada archivo**: `contracts/v1/…` del repositorio pasa a `contracts/nube/v1/…`, y
  `docs/INTEGRACION_ADEL_POS.md` pasa a `docs/nube/INTEGRACION.md`.
- **Contrato**: versión `1.1.1`, SHA-256 `431519116899bde24acb97e002a16d277e62d30d7360e3d2396428be44588efb`.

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
| `contracts/nube/v1/CAMBIOS.md`                                            | 42970  | `cb05a8cfa55983b21eac56f28ae69bcc50e116a57af2b6d2933b1cfc2bdc8f38` |
| `contracts/nube/v1/CONTRATO_NUBE_ADEL_POS.md`                             | 143473 | `431519116899bde24acb97e002a16d277e62d30d7360e3d2396428be44588efb` |
| `contracts/nube/v1/README.md`                                             | 8965   | `680e2d62d8e22306b7dfcb4b3d9646fe4a927cc467e38f876742e90024302cc0` |
| `contracts/nube/v1/fixtures/vectors.json`                                 | 534841 | `e109437741ff22d3fb9fa7c4bc4def1e1cb6c1691859036077fdba887c3eac84` |
| `contracts/nube/v1/generate-fixtures/cases.go`                            | 36291  | `f113ef8bed3217cc557472ab27b369adaac81b8e7bc1d55e6f285ef5eb81f160` |
| `contracts/nube/v1/generate-fixtures/examples.go`                         | 25681  | `53d4a2d7babb0f0a6542e59dfe3c42756535c6628c0d071b4ddef849bce5d466` |
| `contracts/nube/v1/generate-fixtures/go.mod`                              | 159    | `9320fa39fcbb9c10bd71a6749a0d7bd743f5ce5444157028d1d6da48397154eb` |
| `contracts/nube/v1/generate-fixtures/identities.go`                       | 5669   | `2edd35edcd0bfc7ff0c1638b6d3a3fa7ca65ac2b7c9fe65fdfedf5655ed9db20` |
| `contracts/nube/v1/generate-fixtures/jsonout.go`                          | 4053   | `724b5dd6dbe25f9d9ea38ab478e21be3e3ecf2abb480bf685d39f84cedfc3a9d` |
| `contracts/nube/v1/generate-fixtures/main.go`                             | 6648   | `d5c73a765e3842fb7fb9562aa065b7aba339a6974a4758375af7f02c8063e67e` |
| `contracts/nube/v1/generate-fixtures/scenarios.go`                        | 70665  | `b42899cbf92853c30b871cd83331c494442977c314b733b45f0012031ae1914a` |
| `contracts/nube/v1/generate-fixtures/signatures.go`                       | 25182  | `ff7100af633dfad0de54aa95e6e6c25cfe75f147960bfef0ed4e3d20246e9b8d` |
| `contracts/nube/v1/openapi.yaml`                                          | 91111  | `865de56d48b7cb23763659f0b022febd8f888d55c036c443a51f600071161e91` |
| `contracts/nube/v1/reference/batch.go`                                    | 14839  | `dd06ba43552513a2c478e3f854a2795ab21ac0361f7a1c1fbb475f4129cffbbd` |
| `contracts/nube/v1/reference/client.go`                                   | 26350  | `1c72ab9e364722a84c47c9337502e8781761fa0efe5410e3049a75ab6ddfc68b` |
| `contracts/nube/v1/reference/client_test.go`                              | 4743   | `bfecc7888866bb3d1e266a23dc9895914c776658c5bb7c22b9f6e99f3c1c4c46` |
| `contracts/nube/v1/reference/clock.go`                                    | 1081   | `17fdb85e5cb8d16eddc818ac8844c5e1c58c30b350d4367109218be2d387cb0b` |
| `contracts/nube/v1/reference/contract_doc_test.go`                        | 14119  | `026d489c8bf87ea70fc2bdb31a08553bfb3b74f2e558b23bec1c8c5a992282ab` |
| `contracts/nube/v1/reference/decimal.go`                                  | 2225   | `16ddea539a7f6ad005a7c44541ae9afe7ce8593bb3a03e6cd98efc97a8864c27` |
| `contracts/nube/v1/reference/doc.go`                                      | 1128   | `395e4410b257f9f87e5f38464a26ff024e31ad1337c1dcaad1daf736b962b5bf` |
| `contracts/nube/v1/reference/encoding.go`                                 | 5471   | `e5bd563f9b988878d31a56a55fa4d74998e86a597ba474c2faa7d25333db8633` |
| `contracts/nube/v1/reference/errors.go`                                   | 13551  | `b37f1dd059152c501f441c75568d09b153ccc68bd02a2c40586ea2a83eb2d155` |
| `contracts/nube/v1/reference/go.mod`                                      | 47     | `8ea590de84765f7164da3dbb4f8c06f30e1b980c3b9b887ba13c4a08cf0b9d63` |
| `contracts/nube/v1/reference/linkcode.go`                                 | 3749   | `b6fc278b98a6f40f634ca23ebabcc1df6546852d159710511627ad3c721c870f` |
| `contracts/nube/v1/reference/messages.go`                                 | 7290   | `d133acb393bb199d31cfcc1beaf1ab8210b7215c91f67757606f5512534b248c` |
| `contracts/nube/v1/reference/records.go`                                  | 27362  | `0e6aa4bd1550efd3c7dfd3cfe7b3c673aaf48edd9308fb2b42a74b4292226d15` |
| `contracts/nube/v1/reference/recordtypes_gen.go`                          | 56877  | `50624b1b7e23467bfc7d47cd112873b131747ed68b8da641110796d2680aa134` |
| `contracts/nube/v1/reference/sample.go`                                   | 2152   | `e8c3a6f8c7287c70ca85d9978c043ad62d522507b4b1a4fbb1081b7ab26cb1fb` |
| `contracts/nube/v1/reference/schemas_test.go`                             | 7010   | `5406d0da644975fb5eb52078b2f0b468f8fc4c5b6787842179cb642ac665f67e` |
| `contracts/nube/v1/reference/vectors_test.go`                             | 32300  | `8352a7a3875cc86ee306cb97580d9bc3c47964a14178fb11973d900b66852123` |
| `contracts/nube/v1/schemas/annex-columns.json`                            | 90146  | `28e88f50a6fb28cd10c297dc1e79720c922994246e0d19f08f2d1dae0c2a470d` |
| `contracts/nube/v1/schemas/batch.schema.json`                             | 6618   | `25ebc0788cfa9240be7459a27b4284de85d08f66584442998a327d710c6d0855` |
| `contracts/nube/v1/schemas/error.schema.json`                             | 15631  | `c136a792d85e9ec1254ed07ecbc7fec63f80274dfcf464cd94a62e3fc8b5b04b` |
| `contracts/nube/v1/schemas/record-types.json`                             | 109231 | `7ec0740b2bf404b3279ce5d3886ef2b624eb622e8e59077c935d1b2e3f42e54a` |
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
| `contracts/nube/v1/schemas/requests.schema.json`                          | 9649   | `ef97e26958d45af8e0097d95084e452cc96edcff809641788ca1553fc5be9c0d` |
| `contracts/nube/v1/schemas/responses.schema.json`                         | 29821  | `f5f1adc0e3c1759ecfc8f52e7ca34f50d606890375c996e6015709c3e06793c2` |
| `docs/nube/INTEGRACION.md`                                                | 119320 | `52cf7baad6d1c394f1725d960485d797dc43021e7620c1e84e26c7cc089a9d6e` |
