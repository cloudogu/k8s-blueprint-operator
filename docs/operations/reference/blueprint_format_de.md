# Blueprint-Format

Das Blueprint bietet die Möglichkeit Dogus und Konfigurationen hinzuzufügen oder zu entfernen.
Für Dogus können ebenfalls spezielle Konfigurationen definiert werden.
Diese werden an die entsprechenden Dogu-CRs geschrieben und werden nicht in der EcoSystem-Registry gespeichert.

Folgend werden alle Felder des Blueprint beschrieben und mit Beispielen veranschaulicht.

## BlueprintApi

* Pflichtfeld
* Datentyp: string
* Inhalt: Das Feld `blueprintApi` gibt die API-Version des Blueprints an.
* Beispiel: `blueprintApi: "v3"`

## Dogus

* Pflichtfeld
* Datentyp: Array<dogu>
* Inhalt: Das Feld `dogus` ist eine Liste von Dogus und beschreibt den Zustand der Dogus im System.
* Beispiel:
```
dogus:
  - name: official/mysql
    version: 8.4.6-1
```

### Dogu

Ein Dogu kann folgende Felder beinhalten:

#### Name

* Pflichtfeld
* Datentyp: string
* Inhalt: Gibt den Namen inklusive Dogu-Registry-Namespace des Dogus an.
* Beispiel: `name: "official/cas"`

#### Absent

* Datentyp: boolean
* Inhalt: Gibt an, ob ein Dogu entfernt werden soll.
* Beispiel: `absent: true`

#### Version

* Bei `absent=true` optional. Sonst is die Version ein Pflichtfeld.
* Datentyp: string
* Inhalt: Gibt die Version des Dogus an. Das Format hängt von der `doguApiVersion` ab:
  * v2: die Dogu-Version im Format `X.Y.Z-N`, z.B. `12.15-2`.
  * v3: die Chart-Version im Semver-Format, z.B. `1.2.0`. Dev- und Prerelease-Versionen wie `0.0.1-dev.3` oder `1.0.0-rc.1` sind erlaubt.
    Build-Metadaten (`+...`) werden beim Vergleich ignoriert, `1.0.0-dev.3+abc` gilt also als gleich zu `1.0.0-dev.3`.
* Beispiel (v2): `version: "12.15-2"`
* Beispiel (v3): `version: "1.0.0-dev.3"`

> Downgrades sind nicht erlaubt, weder für v2- noch für v3-Dogus.

#### DoguApiVersion

* Optional
* Datentyp: Enum <v2; v3>
* Standardwert: `v2`
* Inhalt: Gibt an, ob das Dogu ein v2-Dogu oder ein Helm-Chart-basiertes v3-Dogu ist.
  Die `doguApiVersion` bestimmt das Format von `version` und wie das Dogu konfiguriert wird:
  * v2-Dogus werden über `platformConfig` und `config.dogus` konfiguriert.
  * v3-Dogus werden über `values` und `mappedValues` konfiguriert.
* Beispiel: `doguApiVersion: v3`

> Um ein installiertes v2-Dogu auf v3 zu migrieren, wird es im Blueprint mit `doguApiVersion: v3` und der Chart-Version angegeben.
> Die Migration selbst führt der Dogu-Operator durch.
> Bis dahin zeigt der Blueprint-Status für dieses Dogu `migrate to v3` unter `neededActions`.
> Ein v3-Dogu lässt sich nicht zurück auf v2 umstellen.
> Ein `absent`-Eintrag muss dieselbe `doguApiVersion` haben wie das installierte Dogu.

#### Values

* Optional, nur für v3-Dogus erlaubt
* Datentyp: object
* Inhalt: Überschreibt Werte des Helm-Charts des Dogus (`values.yaml`). Die Struktur gibt das Chart vor.
* Beispiel:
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

* Optional, nur für v3-Dogus erlaubt
* Datentyp: map[string]string
* Inhalt: Setzt Meta-Werte, die das Dogu auf Werte seines Helm-Charts abbildet, z.B. ein Log-Level für alle Container.
  Welche Schlüssel es gibt, legt das Dogu fest.
* Beispiel:
```
dogus:
  - name: "official/redmine"
    doguApiVersion: v3
    version: "1.2.3"
    mappedValues:
      mainLogLevel: "debug"
```

> Das Blueprint bestimmt `values` und `mappedValues` eines v3-Dogus vollständig.
> Fehlen sie im Blueprint, werden sie in der Dogu-CR geleert.
> Manuelle Änderungen in der Dogu-CR werden auf den Stand des Blueprints zurückgesetzt.
> Ausnahme: Solange der Debug-Mode aktiv ist, behalten installierte v3-Dogus den `mainLogLevel` aus der Dogu-CR, auch wenn er dort nicht gesetzt ist.

#### PlatformConfig

* Nur für v2-Dogus erlaubt

Das Feld `platformConfig` bietet die Möglichkeit für die Ausführungsplattform (z.B. Kubernetes) spezifische Konfigurationen zu übergeben.
Mit dieser Konfiguration können Ressourcen und Reverse-Proxy-Konfigurationen definiert werden.

##### Resource.minVolumeSize

* Optional
* Datentyp: string
* Inhalt: Gibt die minimale Volume-Size eines Dogus an. Falls das aktuelle Volume kleiner ist, wird eine Volume-Vergrößerung durchgeführt. Die Einheit muss mit dem Binär-Prefix angegeben werden (z.B. `Mi` oder `Gi`).
* Beispiel:
```
dogus: 
  name: "official/nexus"
  version: "3.59.0-2"
  platformConfig: 
    resource: 
      minVolumeSize: "5Gi"
```

> Der Dogu-Operator erstellt Dogus mit 2Gi Volumes. Das Nexus-Dogu benötigt ein größeres Volume und muss
> über diesen Eintrag konfiguriert werden.

> Das Verkleinern von existieren Volumes wird nicht unterstützt. Initial kann ein beliebiger Wert eingestellt werden.

##### ReverseProxy.maxBodySize

* Optional
* Datentyp: string
* Inhalt: Gibt die maximale Dateigröße für HTTP-Request an (`0`=unbegrenzt). Die Einheit muss mit dem Dezimal-Prefix angegeben werden (z.B. `M` oder `G`).
* Beispiel:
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
* Datentyp: string
* Inhalt: Definiert ein Rewrite-Target.
* Beispiel:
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
* Datentyp: string
* Inhalt: Fügt beliebige zusätzliche Proxy-Konfiguration hinzu.
* Beispiel:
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
* Datentyp: Array
* Inhalt: Das Feld `additionalDataMounts` ist eine List die Elemente von Typ `AdditionalMount` enthält
* Beispiel:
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

* Datentyp: AdditionalMount
* Inhalt: Ein `AdditionalMount` definiert eine Quelle und ein Zielvolume, um Files in ein Dogu zu mounten.

###### AdditionalMount.SourceType

* Pflichtfeld
* Datentyp: Enum <ConfigMap; Secret>
* Inhalt: SourceType legt den Typ der Quelle fest.
  Gültige Optionen sind:
    - ConfigMap - Daten, die in einer kubernetes ConfigMap gespeichert sind.
    - Secret - Daten, die in einem kubernetes Secret gespeichert sind.
* Beispiel: `sourceType: ConfigMap`

###### AdditionalMount.Name

* Pflichtfeld
* Datentyp: String
* Inhalt: Name ist der Name der Datenquelle.
* Beispiel: `name: my-configmap`

###### AdditionalMount.Volume

* Pflichtfeld
* Datentyp: String
* Inhalt: Volume ist der Name des Volumes, in das die Daten gemountet werden sollen. Dieses wird in der jeweiligen
  dogu.json definiert.
* Beispiel: `volume: importHistory`

###### AdditionalMount.Subfolder

* Optional
* Datentyp: String
* Inhalt: Subfolder definiert einen Unterordner, in dem die Daten innerhalb des Volumes abgelegt werden sollen.
* Beispiel: `subfolder: "my-configmap-subfolder"`

## Config

Mit dem Feld `config` können globale und dogu-spezifische Konfigurationen der EcoSystem-Registry bearbeitet werden.
Außerdem ist es möglich Konfigurationen für Dogus verschlüsselt zu speichern.

### global

* Optional
* Datentyp: Array<configEntry>
* Inhalt: Setzt globale Konfigurationen.
* Beispiel:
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
* Datentyp: map[string]Array<configEntry>
* Inhalt: Setzt Konfigurationen für Dogus. Nur für v2-Dogus erlaubt, v3-Dogus werden über `values` und `mappedValues` konfiguriert.
* Beispiel:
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

* Datentyp: string
* Inhalt: Gibt den Schlüssel der Konfiguration an.
* Beispiel: `key: "key1"`

#### value

* Optional
* Datentyp: string
* Inhalt: Gibt den Wert der Konfiguration an.
* Beispiel: `value: "value1"`

#### absent

* Optional
* Datentyp: boolean
* Inhalt: Gibt an, ob der Konfigurationsschlüssel gelöscht werden soll. Wird dieser Wert gesetzt, muss lediglich der `key` mit angegeben werden.
* Beispiel: `absent: true`

#### sensitive

* Optional
* Datentyp: boolean
* Inhalt: Gibt an, ob die Konfiguration sensibel ist (und entsprechend gespeichert werden soll).
* Beispiel: `sensitive: true`.

#### secretRef

Die `SecretReference` kann genutzt werden, um statt eines `value` einen `key` aus einem Secret zu verwenden.

##### name

* Datentyp: string
* Inhalt: Gibt den Namen des Secrets an.
* Beispiel: `name: "my-secret"`

##### key

* Datentyp: string
* Inhalt: Gibt den Namen des Schlüssels aus dem Secret an.
* Beispiel: `key: "my-secret-key"`

## Beispiel: v2- und v3-Dogus

Das folgende Blueprint installiert ein v2-Dogu und ein v3-Dogu nebeneinander:

```yaml
apiVersion: k8s.cloudogu.com/v3
kind: Blueprint
metadata:
  name: blueprint-with-v3-dogus
spec:
  displayName: "Mixed v2 and v3 dogus"
  blueprint:
    dogus:
      # ein v2-Dogu (doguApiVersion ist standardmäßig v2)
      - name: "official/postgresql"
        version: "14.15-3"
        platformConfig:
          resource:
            minVolumeSize: "5Gi"
      # ein v3-Dogu, konfiguriert über values und mappedValues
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
        # Dogu-Konfiguration ist nur für v2-Dogus erlaubt
        postgresql:
          - key: "logging/root"
            value: "INFO"
```

Diese Kombinationen machen ein Blueprint ungültig:

* `platformConfig` für ein v3-Dogu
* `values` oder `mappedValues` für ein v2-Dogu
* Einträge unter `config.dogus` (auch sensible) für ein Dogu, das im Blueprint ein v3-Dogu ist
* ein v2-Dogu, das ein v3-Dogu zwingend als Abhängigkeit braucht (v2-Dogus können nicht von v3-Dogus abhängen)
