# Ein Dogu konfigurieren

Die Konfiguration für Dogus und das gesamte Cloudogu EcoSystem kann deklarativ innerhalb der `Blueprint`-Ressource im Abschnitt `spec.blueprint.config` verwaltet werden. Dies ermöglicht es Ihnen, Ihre Konfiguration zusammen mit Ihren Anwendungsdefinitionen in der Versionskontrolle zu verwalten.

## Konfigurationsbereiche

Es gibt zwei Bereiche für die Konfiguration:

1.  **Globale Konfiguration (`config.global`):** Diese Schlüssel-Wert-Paare gelten für das gesamte EcoSystem und sind für alle Dogus zugänglich.
2.  **Dogu-spezifische Konfiguration (`config.dogus`):** Diese Schlüssel-Wert-Paare sind auf ein einzelnes Dogu ausgerichtet.

> Beide Bereiche gelten für v2-Dogus. 
> v3-Dogus werden anders konfiguriert, siehe [v3-Dogus konfigurieren](#v3-dogus-konfigurieren).

```yaml
# blueprint.yaml
spec:
  blueprint:
    config:
      global:
        # Globale Schlüssel-Wert-Paare
      dogus:
        # Dogu-spezifische Schlüssel-Wert-Paare
        <dogu-name>:
          # ...
```

---

## Klartext-Konfiguration setzen

Für normale Konfigurationen können Sie Werte direkt im Blueprint angeben. Der Operator speichert diese in einer Kubernetes `ConfigMap` und mounted sie in das entsprechende Dogu.

### Beispiel

```yaml
config:
  global:
    - key: "admin/mail"
      value: "admin@my-ces.com"
  dogus:
    redmine:
      - key: "logging/root"
        value: "DEBUG"
```

- Der globale Schlüssel `admin/mail` wird auf `admin@my-ces.com` gesetzt.
- Für das `redmine`-Dogu wird der Schlüssel `logging/root` auf `DEBUG` gesetzt.

---

## Sensible Konfiguration setzen

Bei sensiblen Daten wie Passwörtern oder API-Token dürfen Sie den Wert nicht direkt im Blueprint platzieren. Stattdessen beziehen Sie ihn aus einem vorhandenen Kubernetes `Secret`.

Dazu markieren Sie die Konfiguration als `sensitive: true` und geben eine `secretRef` an, die auf den Namen des `Secret` und den `key` innerhalb dieses Secrets verweist.

**Voraussetzung:** Das Kubernetes `Secret`, auf das Sie verweisen, muss existieren, bevor Sie das Blueprint anwenden.

### Beispiel

Stellen Sie zunächst sicher, dass ein Secret existiert:
```yaml
# mein-ldap-secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: ldap-credentials
stringData:
  password: "super-geheimes-passwort"
```

Referenzieren Sie es dann in Ihrem Blueprint:
```yaml
config:
  dogus:
    usermgmt:
      - key: "ldap/password"
        sensitive: true
        secretRef:
          name: "ldap-credentials" # Name des Secrets
          key: "password"         # Schlüssel innerhalb des Secrets
```

---

## Einen Konfigurationsschlüssel löschen

Um einen Konfigurationsschlüssel aus dem EcoSystem zu entfernen, markieren Sie ihn als `absent: true`.

### Einen Klartext-Schlüssel löschen

Bei normalen, nicht-sensiblen Schlüsseln müssen Sie nur den `key` und `absent: true` angeben.

```yaml
config:
  global:
    # Dies entfernt den 'logging/root'-Schlüssel aus der globalen Konfiguration
    - key: "logging/root"
      absent: true
```

### Einen sensiblen Schlüssel löschen

Um einen sensiblen Konfigurationsschlüssel zu entfernen, müssen Sie **sowohl** `absent: true` als auch `sensitive: true` angeben. Dies weist den Operator an, den Schlüssel im Secret-Speicher des Dogus anstelle seiner öffentlichen ConfigMap zu suchen.

```yaml
config:
  dogus:
    usermgmt:
      # Dies entfernt den sensiblen 'ldap/password'-Schlüssel
      - key: "ldap/password"
        absent: true
        sensitive: true
```

---

## v3-Dogus konfigurieren

v3-Dogus basieren auf Helm-Charts und haben keine Dogu-Konfiguration. Sie konfigurieren sie direkt am Dogu in `spec.blueprint.dogus`:

- **`values`:** überschreibt Werte des Helm-Charts des Dogus. Die Struktur gibt das Dogu vor.
- **`mappedValues`:** setzt Meta-Werte, die das Dogu auf Werte seines Charts abbildet, z.B. ein Log-Level für alle Container. Welche Schlüssel es gibt, legt das Dogu fest.

### Beispiel

```yaml
dogus:
  - name: "official/redmine"
    doguApiVersion: v3
    version: "1.2.3"
    values:
      resources:
        limits:
          memory: "512Mi"
    mappedValues:
      mainLogLevel: "debug"
```

### Das Blueprint bestimmt die Values

Der Operator schreibt `values` und `mappedValues` in die Dogu-CR. Das Blueprint bestimmt sie vollständig:

- Fehlen `values` oder `mappedValues` im Blueprint, werden sie in der Dogu-CR geleert.
- Manuelle Änderungen an `values` oder `mappedValues` in der Dogu-CR werden auf den Stand des Blueprints zurückgesetzt.
- Ausnahme: Für `mainLogLevel` gilt im Debug-Mode eine eigene Regel, siehe [Log-Level im Debug-Mode](#log-level-im-debug-mode).

Um die Konfiguration eines v3-Dogus dauerhaft zu ändern, ändern Sie sie im Blueprint.

### Log-Level im Debug-Mode

Solange der Debug-Mode aktiv ist, behalten installierte v3-Dogus den `mainLogLevel` aus der Dogu-CR, auch wenn er dort nicht gesetzt ist. Alle anderen Änderungen am Dogu werden weiter ausgerollt, z.B. Version, `values` und übrige `mappedValues`.

- Der Debug-Mode ist aktiv, solange die CR `debug-mode` existiert und ihre Phase nicht `Completed` ist. Auch in der Phase `Failed` ist er aktiv, weil der Debug-Mode-Operator es weiter versucht.
- Eine Änderung von `mainLogLevel` im Blueprint greift erst beim nächsten Abgleich nach dem Ende des Debug-Modes.
- Wird ein v3-Dogu neu installiert oder ein Dogu von v2 auf v3 migriert, gilt der `mainLogLevel` aus dem Blueprint.

Für v2-Dogus werden Änderungen an `logging/root` ebenso erst nach dem Ende des Debug-Modes angewendet.

---

## Konfigurationsregeln und Validierungen

Der Blueprint-Operator erzwingt mehrere Regeln, um sicherzustellen, dass die Konfiguration gültig ist. Ein ungültiges Blueprint schlägt bei der Validierung fehl und wird nicht angewendet. Die folgenden Kombinationen sind **nicht erlaubt**:

- Ein Konfigurationseintrag kann **nicht** gleichzeitig einen `value` haben und `absent: true` sein.
- Ein Konfigurationseintrag kann **nicht** gleichzeitig eine `secretRef` haben und `absent: true` sein.
- Ein Konfigurationseintrag kann **nicht** gleichzeitig einen `value` und eine `secretRef` haben.
- Ein Konfigurationseintrag mit einer `secretRef` **muss** auch `sensitive: true` sein.
- Ein Konfigurationseintrag mit `sensitive: true` **muss** `secretRef` verwenden und darf keinen Klartext-`value` haben.
- Ein v3-Dogu darf **keine** Einträge unter `config.dogus` haben, auch keine sensiblen.
- Ein v2-Dogu darf **keine** `values` oder `mappedValues` haben.

---

## Vollständiges Beispiel

Hier ist ein Blueprint, das alle Konfigurationstypen demonstriert:

```yaml
apiVersion: k8s.cloudogu.com/v2
kind: Blueprint
metadata:
  name: blueprint-mit-config
spec:
  displayName: "Konfigurationsbeispiel"
  blueprint:
    dogus:
      - name: "official/usermgmt"
        version: "2.8.1-1"
      - name: "official/redmine"
        version: "5.1.2-3"
    config:
      global:
        # Einen globalen Klartextwert setzen
        - key: "admin/mail"
          value: "admin@my-ces.com"
        # Einen globalen Schlüssel entfernen
        - key: "old/global/key"
          absent: true
      dogus:
        usermgmt:
          # Einen sensiblen Wert aus einem Secret setzen
          - key: "ldap/password"
            sensitive: true
            secretRef:
              name: "ldap-credentials"
              key: "password"
          # Einen sensiblen Schlüssel entfernen
          - key: "old/ldap/password"
            absent: true
            sensitive: true
        redmine:
          # Einen dogu-spezifischen Klartextwert setzen
          - key: "logging/root"
            value: "DEBUG"
```