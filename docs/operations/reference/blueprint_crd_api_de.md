# Blueprint API Referenz

Die `Blueprint` Custom Resource ist im `k8s-blueprint-lib` Repository definiert.

Die kanonische Dokumentation für das Format, einschließlich aller möglichen Felder und ihrer Beschreibungen, wird in diesem Repository gepflegt.

[**Offizielle Blueprint Format Dokumentation ansehen**](https://github.com/cloudogu/k8s-blueprint-lib/blob/develop/docs/operations/blueprint_format_de.md)

## Dogu-Felder für v3-Dogus

Seit `k8s-blueprint-operator-crd` 3.3.0 kann ein Dogu in `spec.blueprint.dogus` zusätzlich diese Felder haben:

* `doguApiVersion`: `v2` (Standard) oder `v3`
* `values`: Werte des Helm-Charts, nur für v3-Dogus
* `mappedValues`: Meta-Werte des Dogus, nur für v3-Dogus

Details und Regeln stehen unter [Blueprint-Format](blueprint_format_de.md).
