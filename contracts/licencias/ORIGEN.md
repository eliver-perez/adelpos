# Origen de los archivos del contrato de licencias

Los archivos de `contracts/licencias/v1/` y los dos documentos de `docs/licencias/` que lista la tabla son **copias
exactas, de solo lectura**, del repositorio del servidor de licencias. **No se editan, no se formatean y no se
regeneran** en AD-EL POS: si algo no coincide con la integración, el error está en la integración o se propone una
versión nueva del contrato. Las rutas copiadas están en `.prettierignore` y `.editorconfig` para que ninguna herramienta
las toque.

- **Repositorio**: `https://github.com/eliver-perez/adelpos-license-server`
- **Etiqueta**: `v1.1.1` (objeto de la etiqueta `414d1eedaaebee60abdfce8f2ee3c6a8c3a21dbf`)
- **Commit**: `52537a23a533b8ea4f7f87ae0d203f39a9e5eb41` (02/12/2026, «Etapa 7, Fase 3: cierre de la etapa y versión
  1.1.1»)
- **Copiado**: 02/12/2026, en la Fase A de la etapa L2. Reemplaza por completo la copia anterior, la de la etiqueta
  `v1.0.0` (commit `309dcff220430669c6167579d51145b4c8b8cbd5`, copiada el 23/11/2026 en la Fase 0 de la etapa L1,
  contrato SHA-256 `e3435f16e27e11c85ac263ef2accfa72aad07cf30dbcdee0a0b8b22326314058`). Ningún archivo de la `v1.0.0`
  desapareció en la `v1.1.1`.
- **Origen de cada archivo**: `contracts/v1/…` del repositorio pasa a `contracts/licencias/v1/…`, y
  `docs/CONTRATO_LICENCIAS_ADEL_POS.md` y `docs/INTEGRACION_ADEL_POS.md` pasan a `docs/licencias/` con el mismo
  nombre.
- **Contrato**: versión 1.1 (con la revisión editorial del Anexo C), SHA-256
  `4c9ca4f6fea4e35c2c09549d6772a9c3e807aa8a778e47a921faeedad4459ef0`.

El enlace de `contracts/licencias/v1/README.md` al contrato (`../../docs/CONTRATO_LICENCIAS_ADEL_POS.md`) es el del
repositorio de origen; en AD-EL POS el contrato está en
[`docs/licencias/CONTRATO_LICENCIAS_ADEL_POS.md`](../../docs/licencias/CONTRATO_LICENCIAS_ADEL_POS.md).

Para comprobar las copias:

```sh
sed -n 's/^| `\([^`]*\)` *| *[0-9]* *| `\([0-9a-f]\{64\}\)` *|$/\2  \1/p' contracts/licencias/ORIGEN.md | shasum -a 256 -c
```

El verificador de referencia se ejecuta igual que en el repositorio de origen (§2 de la guía):

```sh
env GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go run -C contracts/licencias/v1/verify . ../fixtures/vectors.json
```

## SHA-256 de cada archivo copiado

| Archivo                                                                        | Bytes  | SHA-256                                                            |
| ------------------------------------------------------------------------------ | ------ | ------------------------------------------------------------------ |
| `contracts/licencias/v1/README.md`                                             | 21434  | `9de57abe1123f1dfe20ec29e31b2faf19962ea80325072731b0e7b6eb6d15d50` |
| `contracts/licencias/v1/fixtures/licenses/closing-deactivated.lic`             | 1297   | `a209b887bbd638dc0800b4b9f9f804e41151ace2ff50f51b52646ff802ed4a69` |
| `contracts/licencias/v1/fixtures/licenses/closing-revoked.lic`                 | 1269   | `134045617ac0ea1c69341778ea7e95b05f9d83baad3bbd9082452fac03fa49c0` |
| `contracts/licencias/v1/fixtures/licenses/closing-transferred.lic`             | 1253   | `60c0793ce1bc97d8b832cc41173e38ec7344ab0371acf8205abac07e6c599d3f` |
| `contracts/licencias/v1/fixtures/licenses/cloud-addon-perpetual.lic`           | 1386   | `4cf176670e64810aa2840de1a0de334956378a500c39285dbefbca5a440f4b7a` |
| `contracts/licencias/v1/fixtures/licenses/cloud-addon-subscription.lic`        | 1426   | `17e5a62cae7950694fb7a966069561c249362ef8f6593c3f2eb476031ec90edc` |
| `contracts/licencias/v1/fixtures/licenses/cloud-beyond-license.lic`            | 1430   | `e41526bcd3766cc9d0f28f78e0a1d0bf8bfcd81dcab914b719b5b91d11c4f155` |
| `contracts/licencias/v1/fixtures/licenses/cloud-by-plan.lic`                   | 1429   | `65a54a05284cf5e96d08091b60698867eb044ab877579e843f010e28edee1725` |
| `contracts/licencias/v1/fixtures/licenses/cloud-closing-deactivated.lic`       | 1442   | `1011fb624ab716f609c0997f17f4a14930b5db1fff276bfa88b22fcff939dc09` |
| `contracts/licencias/v1/fixtures/licenses/cloud-expired.lic`                   | 1426   | `f53462bcc03be9bbf04d550b2d6cea07897a0c84710f47d750a34e09afab724a` |
| `contracts/licencias/v1/fixtures/licenses/cloud-feature-without-terms.lic`     | 1325   | `2794b534eea8b2649aed9aa6f5eabc1173c27cf35fdd96c2f36d5126945ec018` |
| `contracts/licencias/v1/fixtures/licenses/cloud-grace-out-of-range.lic`        | 1430   | `24f0bc4c2ff152ebf596445c1c3d1b86e6d442b13e053efbf0aba0a0d1e844f0` |
| `contracts/licencias/v1/fixtures/licenses/cloud-in-grace.lic`                  | 1426   | `9c7e2cbe0f49bfcf38347365e9db544e5de41041bcf81b59fa337a8c7fc8d574` |
| `contracts/licencias/v1/fixtures/licenses/cloud-source-empty.lic`              | 1424   | `05ab4c4201cda85e0f7f73f0c50066cbb1aaed285273f583842f85dfbafb5931` |
| `contracts/licencias/v1/fixtures/licenses/cloud-source-unknown.lic`            | 1436   | `ad846d20454bee7ad2a18c5ad5e3b909a7726106da1d4c43c4f686697a60edd0` |
| `contracts/licencias/v1/fixtures/licenses/cloud-terms-extra-field.lic`         | 1452   | `bbebe71be83109f1abf68706cd370aa6ea791e48d969e98c6584c7f274f10407` |
| `contracts/licencias/v1/fixtures/licenses/cloud-terms-without-feature.lic`     | 1413   | `3047a62c8e6834015ec38c33c11d25b7aaaabbe9302923a5661ab230f346c633` |
| `contracts/licencias/v1/fixtures/licenses/custom.lic`                          | 1274   | `7b6d4706f5a9cd9043bd1874bd5c1781b0ca6000f80f8c2d38ae05ad43699d06` |
| `contracts/licencias/v1/fixtures/licenses/malformed-terms.lic`                 | 3072   | `972120693ae3019f6e282e5c28838032f93f6882e616f89133ff0be0df68ac61` |
| `contracts/licencias/v1/fixtures/licenses/perpetual-0-months.lic`              | 1240   | `6ca52903f2cbba46da127d5d35863be2dc731f0d248f3b339b31c3896877ecf2` |
| `contracts/licencias/v1/fixtures/licenses/perpetual-12-months.lic`             | 1236   | `2492e5af9f4d11e2c16011cd39eed7b6fecec8bec6417b378c8e4d00358b1662` |
| `contracts/licencias/v1/fixtures/licenses/perpetual-6-months.lic`              | 1240   | `8b4917e4823b93798340e32b75d83e58a059d1afbe240cf8d0a29e365fecbe16` |
| `contracts/licencias/v1/fixtures/licenses/perpetual-with-maintenance.lic`      | 1240   | `c303a860aa16d66e22bc06f988c42f92c77fe111f68ad188571dacabaef29e7b` |
| `contracts/licencias/v1/fixtures/licenses/plan-upgrade.lic`                    | 1280   | `634f2d9ae8c2508e43b409153adece5c302a20e32456dee470333b5e37a667eb` |
| `contracts/licencias/v1/fixtures/licenses/renewed-subscription.lic`            | 1282   | `a3ae362b9df3d615f9f8e47bb6b6d0c40aa05df18a819b3a53cbe83fc3fed65e` |
| `contracts/licencias/v1/fixtures/licenses/rotated-key.lic`                     | 1236   | `f8323fd656df1f18c8ea89f7dd1afcef324fc73d7bbb7d9a0d71c12b2b4dbb1d` |
| `contracts/licencias/v1/fixtures/licenses/scheduled-reduction-applied.lic`     | 1277   | `e0d6167a4177e3c8080112efce6a807d077938f869fa6cdc71d6a2b775ebb5fe` |
| `contracts/licencias/v1/fixtures/licenses/self-service-transfer-before.lic`    | 1284   | `706da9b00ba9b8299cc4c3e89ef31867e5e2ee454ee4bc53163daf68bab45986` |
| `contracts/licencias/v1/fixtures/licenses/self-service-transfer-closing.lic`   | 1297   | `8ccc48c8ecee4a16eac357c1db15ace5859f671d2612e8ae99d3cf8b6483dad2` |
| `contracts/licencias/v1/fixtures/licenses/self-service-transfer-new.lic`       | 1284   | `44ea093442f323ca6a31fca6137e8c45cca8c8a76ad7eeb6f42a52c7b7a29448` |
| `contracts/licencias/v1/fixtures/licenses/subscription-annual.lic`             | 1282   | `6ced9d535bd5b828ef3a28f8e63e6387bcc673b28b347dfbb30c27f4a4d4ba34` |
| `contracts/licencias/v1/fixtures/licenses/subscription-monthly.lic`            | 1284   | `b8cd9be3b6282a23bcad3da81ff9585dc490df6aa30278a171ceb9293fe5700b` |
| `contracts/licencias/v1/fixtures/licenses/trial-15-days.lic`                   | 1261   | `64a4cf50526ccbb3998678f401fb1e6867a102f783d4d0737d93f7f06dda1a66` |
| `contracts/licencias/v1/fixtures/licenses/trial-converted-to-perpetual.lic`    | 1240   | `ad35d847e7dad6f1a236c436bbd5e066cad239ff88f6bd4eafd4930b03466cbb` |
| `contracts/licencias/v1/fixtures/licenses/trial-converted-to-subscription.lic` | 1284   | `9a689c7782578191b53e90d0d675653b7dac35dfc4b4f29f9b48463040d01cbf` |
| `contracts/licencias/v1/fixtures/licenses/unknown-feature.lic`                 | 1570   | `4dc6a0051cae1388f81fb1004a9f797e77d748d0d0facba19c213da530e97737` |
| `contracts/licencias/v1/fixtures/licenses/v1-0-cloud-without-terms.lic`        | 1300   | `17634ae7d933360a53a81503a1a26b1a8d1ffa51a30f22b6a1f3787ba279cdfa` |
| `contracts/licencias/v1/fixtures/licenses/v1-0-with-feature-terms.lic`         | 1429   | `f2936a47d002e97543156d9050505620a7b6df63806280b83cd1ae203a93b621` |
| `contracts/licencias/v1/fixtures/licenses/without-features.lic`                | 1309   | `3b1f8bf95e14fb7019c254e4da3e0b2fc1504b35c20587d2eb935cfa99d360e0` |
| `contracts/licencias/v1/fixtures/requests/activate.licreq`                     | 567    | `b037f9d0a676b5666733f7e650883df823a5da3f77c0fc1ee3701928d7a3d607` |
| `contracts/licencias/v1/fixtures/requests/deactivate.licreq`                   | 666    | `ae237126009e95d64a8e0d15a7e34c9561ebcbaccc4b087b19af74fe51f70f45` |
| `contracts/licencias/v1/fixtures/requests/renew.licreq`                        | 659    | `22a238c0c10fb0c3f4a65e993f259f4f20c6162daef2f898dae4d5a90d6e012a` |
| `contracts/licencias/v1/fixtures/unlocks/valid.unlock`                         | 766    | `e18c06b34b3058a8e5181ae41160809d5535ad08da41ddd234100c59e7958c22` |
| `contracts/licencias/v1/fixtures/vectors.json`                                 | 368065 | `555aefad599c0ac2fe5ccfb0582f52c51ede53b43ab2a68c06900a62bdaf6f23` |
| `contracts/licencias/v1/generate-fixtures.php`                                 | 101709 | `7ef3cf5bf10563de843b156624070e0d16ac4d88dc87f52e59d703c439a0df08` |
| `contracts/licencias/v1/license.schema.json`                                   | 10248  | `6f89a607d7b0fa1a1052512a64cb9391fab62b727dbca75dd1033fd339ed777e` |
| `contracts/licencias/v1/openapi.yaml`                                          | 33748  | `43ec4d7442ea9268bb02f9016f3ad70aab9d456298b40d1922780e44432b7f17` |
| `contracts/licencias/v1/unlock.schema.json`                                    | 3218   | `f8d65045e489a0efdd57d88c825828d833f2ccf984c3d32423cff56ec8d27de3` |
| `contracts/licencias/v1/verify/features.go`                                    | 4903   | `69e891d9626d0f10fe6318062e6fa9171bb9e8398893abd58ac34e87a887fa43` |
| `contracts/licencias/v1/verify/go.mod`                                         | 47     | `9192fc6d8814e29d5ad0627093e89a3e29b02e627b651bd07797f14ead6b33a0` |
| `contracts/licencias/v1/verify/license.go`                                     | 17003  | `1edfb98ba19892e37a7e70ef6be0a1e84cebae8a245d693758c6884cfefd1adf` |
| `contracts/licencias/v1/verify/main.go`                                        | 25275  | `61ba3e12e063eab33af79bfa65802f74b7d7639aa495ab5cee64a34da62268ea` |
| `contracts/licencias/v1/verify/protocol.go`                                    | 3680   | `e98f0d0b5f790640105436dd554533cc079445e8535d9c745bdc49c015a13e69` |
| `contracts/licencias/v1/verify/state.go`                                       | 1907   | `f132027c7eac8abb5d91c284752f69ff37333163d493804979c750f3ac577387` |
| `contracts/licencias/v1/verify/unlock.go`                                      | 6047   | `987948993456541d7b926a467385c75279e9ec5f5f7105c5a23ee93429c63902` |
| `docs/licencias/CONTRATO_LICENCIAS_ADEL_POS.md`                                | 64993  | `4c9ca4f6fea4e35c2c09549d6772a9c3e807aa8a778e47a921faeedad4459ef0` |
| `docs/licencias/INTEGRACION_ADEL_POS.md`                                       | 30379  | `137b89e62eb2ac479f6330739c76e04b1e81382cba0f5372f9d09236d3b98dfc` |
