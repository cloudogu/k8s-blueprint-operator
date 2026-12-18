# Blueprint API Reference

The `Blueprint` Custom Resource is defined in the `k8s-blueprint-lib` repository.

The canonical documentation for the format, including all possible fields and their descriptions, is maintained in that repository.

[**View the official Blueprint Format Documentation**](https://github.com/cloudogu/k8s-blueprint-lib/blob/develop/docs/operations/blueprint_format_en.md)

## Dogu fields for v3 dogus

Since `k8s-blueprint-operator-crd` 3.3.0, a dogu in `spec.blueprint.dogus` can have these fields in addition:

* `doguApiVersion`: `v2` (default) or `v3`
* `values`: Helm chart values, only for v3 dogus
* `mappedValues`: meta values of the dogu, only for v3 dogus

See [Blueprint format](blueprint_format_en.md) for details and rules.
