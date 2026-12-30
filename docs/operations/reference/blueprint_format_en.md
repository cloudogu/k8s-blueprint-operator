# Blueprint format

The blueprint offers the option of adding or removing Dogus and configurations.
Special configurations can also be defined for Dogus.
These are written to the corresponding Dogu CRs and are not saved in the EcoSystem registry.

All fields of the blueprint are described below and illustrated with examples.

## BlueprintApi

* Required
* Data type: string
* Content: The `blueprintApi` field specifies the API version of the blueprint.
* Example: `blueprintApi: "v3"`

## Dogus

* Required
* Data type: Array<Dogu>
* Content: The `dogus` field is a list of Dogus and describes the status of the Dogus in the system.
* Example:
```
dogus:
  - name: official/mysql
    version: 8.4.6-1
```

### Dogu

A Dogu can contain the following fields:

#### Name

* Required
* Data type: string
* Content: Specifies the name including the dogu registry namespace of the Dogu.
* Example: `name: "official/cas"`

#### Absent

* Data type: boolean
* Content: Specifies whether a Dogu should be ommitted.
* Example: `absent: true`

#### Version

* Optional for `absent=true`. Otherwise `version` is required.
* Data type: string
* Content: Specifies the version of the Dogu. The format depends on the `doguApiVersion`:
  * v2: the dogu version in the format `X.Y.Z-N`, e.g. `12.15-2`.
  * v3: the chart version in semver format, e.g. `1.2.0`. Dev and prerelease versions such as `0.0.1-dev.3` or `1.0.0-rc.1` are allowed.
    Build metadata (`+...`) is ignored when versions are compared, so `1.0.0-dev.3+abc` counts as equal to `1.0.0-dev.3`.
* Example (v2): `version: "12.15-2"`
* Example (v3): `version: "1.0.0-dev.3"`

> Downgrades are not allowed, neither for v2 nor for v3 dogus.

#### DoguApiVersion

* Optional
* Data type: Enum <v2; v3>
* Default: `v2`
* Content: Specifies whether the Dogu is a v2 dogu or a Helm-chart-based v3 dogu.
  The `doguApiVersion` determines the format of `version` and how the Dogu is configured:
  * v2 dogus are configured via `platformConfig` and `config.dogus`.
  * v3 dogus are configured via `values` and `mappedValues`.
* Example: `doguApiVersion: v3`

> To migrate an installed v2 dogu to v3, set `doguApiVersion: v3` and the chart version for it in the blueprint.
> The Dogu-Operator carries out the migration itself.
> Until then, the blueprint status shows `migrate to v3` under `neededActions` for this dogu.
> Switching a v3 dogu back to v2 is not possible.
> An `absent` entry must have the same `doguApiVersion` as the installed Dogu.

#### Values

* Optional, only allowed for v3 dogus
* Data type: object
* Content: Overrides values of the Dogu's Helm chart (`values.yaml`). The structure is defined by the chart.
* Example:
```
dogus:
  - name: "official/redmine"
    doguApiVersion: v3
    version: "1.2.3"
    values:
      resources:
        limits:
          memory: "512Mi"
```

#### MappedValues

* Optional, only allowed for v3 dogus
* Data type: map[string]string
* Content: Sets meta values that the Dogu maps to values of its Helm chart, e.g. one log level for all containers.
  Which keys are available is defined by the Dogu.
* Example:
```
dogus:
  - name: "official/redmine"
    doguApiVersion: v3
    version: "1.2.3"
    mappedValues:
      mainLogLevel: "debug"
```

> The blueprint owns `values` and `mappedValues` of a v3 dogu completely.
> If they are missing in the blueprint, they are cleared in the Dogu CR.
> Manual changes in the Dogu CR are rolled back to the state of the blueprint.
> Exception: While the debug mode is active, installed v3 dogus keep the `mainLogLevel` of the Dogu CR, even if it is not set there.

#### PlatformConfig

* Only allowed for v2 dogus

The `platformConfig` field offers the option of transferring specific configurations for the execution platform (e.g. Kubernetes).
This configuration can be used to define resources and reverse proxy configurations.

##### Resource.minVolumeSize

* Optional
* Data type: string
* Content: Specifies the minimum volume size of a Dogu. If the current volume is smaller, a volume increase is performed. The unit must be specified with the binary prefix (e.g. `Mi` or `Gi`).
* Example:
```
dogus: 
  name: "official/nexus"
  version: "3.59.0-2"
  platformConfig: 
    resource: 
      minVolumeSize: "5Gi"
```

> The Dogu-Operator creates Dogus with 2Gi volumes. The Nexus Dogu requires a larger volume and must be configured via this entry.

> Downsizing existing volumes is not supported. The initial value can be set freely.

##### ReverseProxy.maxBodySize

* Optional
* Data type: string
* Content: Specifies the maximum file size for HTTP request (`0`=unlimited). The unit must be specified with the decimal prefix (e.g. `M` or `G`).
* Example:
```
dogus:
  name: "official/nexus"
  version: "3.59.0-2"
  platformConfig: 
    reverseProxy: 
      maxBodySize: "1G"
```

##### ReverseProxy.rewriteTarget

* Optional
* Data type: string
* Content: Defines a rewrite target.
* Example:
```
dogus:
  name: "official/postgresql"
  version: "12.15-2"
  platformConfig: 
    reverseProxy: 
      rewriteTarget: "/"
```

##### ReverseProxy.additionalConfig

* Optional
* Data type: string
* Content: Adds any additional proxy configuration.
* Example:
```
dogus:
  name: "official/postgresql"
  version: "12.15-2"
  platformConfig: 
    reverseProxy: 
      additionalConfig: "<config>"
```

##### AdditionalMounts

* Optional
* Data type: Array
* Contents: The field `additionalDataMounts` is a list that contains elements of type `AdditionalMount`.
* Example:
```
dogus:
  name: "official/nginx-static"
  version: "1.26.3-2"
  platformConfig: 
    additionalMounts: 
      - sourceType: "ConfigMap"
        name: "my-html-configmap"
        volume: "customhtml"
        subfolder: "about"
      - sourceType: "Secret" 
        name: "my-ssh-key-secret"
        volume: "private_data"
```

###### AdditionalMount

* Data type: AdditionalMount
* Contents: An `AdditionalMount` defines a source and a target volume to mount files in a dogu.

###### AdditionalMount.SourceType

* Mandatory field
* Data type: Enum <ConfigMap; Secret>
* Content: SourceType specifies the type of source.
  Valid options are:
    - ConfigMap - Data stored in a kubernetes ConfigMap.
    - Secret - Data stored in a kubernetes Secret.
* Example: `sourceType: ConfigMap`

###### AdditionalMount.Name

* Mandatory field
* Data type: String
* Content: Name is the name of the data source.
* Example: `name: my-configmap`

###### AdditionalMount.Volume

* Mandatory field
* Data type: String
* Content: Volume is the name of the volume in which the data should be mounted. This is defined in the respective dogu.json file.
* Example: `volume: importHistory`

###### AdditionalMount.Subfolder

* Optional
* Data type: String
* Content: Subfolder defines a subfolder in which the data is to be stored within the volume.
* Example: `subfolder: "my-configmap-subfolder"`

## Config

The `config` field can be used to edit global and Dogu-specific configurations of the EcoSystem registry.
It is also possible to save configurations for Dogus in encrypted form.

### global

* Optional
* Data type: Array<configEntry>
* Content: Sets global configurations.
* Example:
```
config: 
  global: 
    - key: "gloval_key1"
      value: "global_value1"
    - key: "global_key2"
      value: "global_value2"
```

### dogus

* Optional
* Data type: map[string]Array<configEntry>
* Content: Sets configurations for Dogus. Only allowed for v2 dogus, as v3 dogus are configured via `values` and `mappedValues`.
* Example:
```
config:
  dogus:
    postgresql:
      - key: "key1"
        value: "value1"
      - key: "key2"
        value: "value2"
```

### configEntry

#### key

* Data type: string
* Content: Specifies the configuration key.
* Example: `key: "key1"`

#### value

* Optional
* Data type: string
* Content: Specifies the configuration value.
* Example: `value: "value1"`

#### absent

* Optional
* Data type: boolean
* Content: Specifies whether the configuration key should be deleted. If this value is set, only the `key` needs to be specified.
* Example: `absent: true`

#### sensitive

* Optional
* Data type: boolean
* Content: Specifies whether the configuration is sensitive (and should be stored accordingly).
* Example: `sensitive: true`.

#### secretRef

The `SecretReference` can be used to use a `key` from a secret instead of a `value`.

##### name

* Data type: string
* Content: Specifies the secret name.
* Example: `name: "my-secret"`

##### key

* Data type: string
* Content: Specifies the name of the key from the secret.
* Example: `key: "my-secret-key"`

## Example: v2 and v3 dogus

The following blueprint installs a v2 dogu and a v3 dogu side by side:

```yaml
apiVersion: k8s.cloudogu.com/v3
kind: Blueprint
metadata:
  name: blueprint-with-v3-dogus
spec:
  displayName: "Mixed v2 and v3 dogus"
  blueprint:
    dogus:
      # a v2 dogu (doguApiVersion defaults to v2)
      - name: "official/postgresql"
        version: "14.15-3"
        platformConfig:
          resource:
            minVolumeSize: "5Gi"
      # a v3 dogu, configured via values and mappedValues
      - name: "official/redmine"
        doguApiVersion: v3
        version: "1.2.3"
        values:
          resources:
            limits:
              memory: "512Mi"
        mappedValues:
          mainLogLevel: "debug"
    config:
      dogus:
        # dogu config is only allowed for v2 dogus
        postgresql:
          - key: "logging/root"
            value: "INFO"
```

The following combinations make a blueprint invalid:

* `platformConfig` for a v3 dogu
* `values` or `mappedValues` for a v2 dogu
* entries under `config.dogus` (sensitive ones included) for a dogu that is a v3 dogu in the blueprint
* a v2 dogu that requires a v3 dogu as a dependency (v2 dogus cannot depend on v3 dogus)
