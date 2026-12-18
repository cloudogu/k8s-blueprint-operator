package ecosystem

import (
	"errors"
	"fmt"

	"github.com/Masterminds/semver/v3"
	"github.com/cloudogu/cesapp-lib/core"
)

// DoguApiVersion defines whether a dogu is a classic v2 dogu or a helm-chart based v3 dogu.
type DoguApiVersion string

const (
	// DoguApiVersionV2 marks a classic dogu. Its versions follow the dogu version format of core.Version.
	DoguApiVersionV2 DoguApiVersion = "v2"
	// DoguApiVersionV3 marks a helm-chart based dogu. Its versions are chart versions in semver format.
	DoguApiVersionV3 DoguApiVersion = "v3"
)

// OrDefault treats an unset dogu API version as v2, the default of the blueprint API.
func (v DoguApiVersion) OrDefault() DoguApiVersion {
	if v == "" {
		return DoguApiVersionV2
	}

	return v
}

// DoguVersion is the version of a dogu. Its format depends on the DoguApiVersion of the dogu.
// The zero value is not a valid version. Use ParseDoguVersion to create one.
type DoguVersion struct {
	raw    string
	core   *core.Version   // set for v2 dogus
	semver *semver.Version // set for v3 dogus
}

// ParseDoguVersion parses the raw version in the format of the given dogu API version.
func ParseDoguVersion(raw string, apiVersion DoguApiVersion) (DoguVersion, error) {
	if raw == "" {
		return DoguVersion{}, errors.New("dogu version must not be empty")
	}

	switch apiVersion {
	case DoguApiVersionV2:
		coreVersion, err := core.ParseVersion(raw)
		if err != nil {
			return DoguVersion{}, fmt.Errorf("could not parse v2 dogu version %q: %w", raw, err)
		}
		return DoguVersion{raw: raw, core: &coreVersion}, nil
	case DoguApiVersionV3:
		semverVersion, err := semver.StrictNewVersion(raw)
		if err != nil {
			return DoguVersion{}, fmt.Errorf("could not parse v3 dogu version %q: %w", raw, err)
		}
		return DoguVersion{raw: raw, semver: semverVersion}, nil
	default:
		return DoguVersion{}, fmt.Errorf("unknown dogu api version %q", apiVersion)
	}
}

// String returns the version exactly as it was parsed.
func (v DoguVersion) String() string {
	return v.raw
}

// ApiVersion returns the dogu API version whose version format this version follows.
func (v DoguVersion) ApiVersion() DoguApiVersion {
	if v.semver != nil {
		return DoguApiVersionV3
	}
	return DoguApiVersionV2
}

// MustParseDoguVersion is like ParseDoguVersion but panics on an invalid version.
// It is intended for tests and constant versions only.
func MustParseDoguVersion(raw string, apiVersion DoguApiVersion) DoguVersion {
	version, err := ParseDoguVersion(raw, apiVersion)
	if err != nil {
		panic(err)
	}
	return version
}

// Compare returns -1, 0 or 1 if this version is older than, equal to or newer than the other version.
// Build metadata is ignored for v3 versions. Versions of different dogu API versions cannot be compared.
func (v DoguVersion) Compare(other DoguVersion) (int, error) {
	if v.isEmpty() || other.isEmpty() {
		return 0, fmt.Errorf("cannot compare an empty dogu version: %q with %q", v.raw, other.raw)
	}
	if v.ApiVersion() != other.ApiVersion() {
		return 0, fmt.Errorf("cannot compare %s dogu version %q with %s dogu version %q",
			v.ApiVersion(), v.raw, other.ApiVersion(), other.raw)
	}

	if v.semver != nil {
		return v.semver.Compare(other.semver), nil
	}

	switch {
	case v.core.IsNewerThan(*other.core):
		return 1, nil
	case v.core.IsOlderThan(*other.core):
		return -1, nil
	default:
		return 0, nil
	}
}

// IsNewerThan returns true if this version is newer than the other one.
// It returns false if the versions cannot be compared.
func (v DoguVersion) IsNewerThan(other DoguVersion) bool {
	result, err := v.Compare(other)
	return err == nil && result > 0
}

// IsOlderThan returns true if this version is older than the other one.
// It returns false if the versions cannot be compared.
func (v DoguVersion) IsOlderThan(other DoguVersion) bool {
	result, err := v.Compare(other)
	return err == nil && result < 0
}

// IsEqualTo returns true if both versions are equal. Build metadata is ignored for v3 versions.
// It returns false if the versions cannot be compared.
func (v DoguVersion) IsEqualTo(other DoguVersion) bool {
	result, err := v.Compare(other)
	return err == nil && result == 0
}

// Equal reports whether both versions are identical, i.e. they have the same raw value and dogu API version.
// Unlike IsEqualTo, build metadata is not ignored. go-cmp uses this method to compare versions.
func (v DoguVersion) Equal(other DoguVersion) bool {
	return v.raw == other.raw && v.ApiVersion() == other.ApiVersion()
}

// CoreVersion returns the version as core.Version for v2 dogus, e.g. to check dependencies with dogu.json.
// It returns false for v3 dogus, as their versions are not in the format of core.Version.
func (v DoguVersion) CoreVersion() (core.Version, bool) {
	if v.core == nil {
		return core.Version{}, false
	}
	return *v.core, true
}

func (v DoguVersion) isEmpty() bool {
	return v.core == nil && v.semver == nil
}
