package ecosystem

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDoguVersion(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		apiVersion DoguApiVersion
		wantErr    string
	}{
		{name: "v2 dogu version", raw: "1.2.3-4", apiVersion: DoguApiVersionV2},
		{name: "v2 rejects prerelease", raw: "1.0.0-rc.1", apiVersion: DoguApiVersionV2, wantErr: "could not parse v2 dogu version \"1.0.0-rc.1\""},
		{name: "v3 release", raw: "1.0.0", apiVersion: DoguApiVersionV3},
		{name: "v3 dev version", raw: "0.0.1-dev.20261210123456", apiVersion: DoguApiVersionV3},
		{name: "v3 prerelease", raw: "1.0.0-rc.1", apiVersion: DoguApiVersionV3},
		{name: "v3 prerelease with build metadata", raw: "1.0.0-dev.3+abc", apiVersion: DoguApiVersionV3},
		{name: "v3 build metadata", raw: "1.2.3+build", apiVersion: DoguApiVersionV3},
		{name: "v3 rejects invalid semver", raw: "1.2.3-4-5_x", apiVersion: DoguApiVersionV3, wantErr: "could not parse v3 dogu version \"1.2.3-4-5_x\""},
		{name: "v3 rejects incomplete version", raw: "1.2", apiVersion: DoguApiVersionV3, wantErr: "could not parse v3 dogu version \"1.2\""},
		{name: "v3 rejects v prefix", raw: "v1.2.3", apiVersion: DoguApiVersionV3, wantErr: "could not parse v3 dogu version \"v1.2.3\""},
		{name: "v3 rejects leading zeros", raw: "01.2.3", apiVersion: DoguApiVersionV3, wantErr: "could not parse v3 dogu version \"01.2.3\""},
		{name: "v3 version with prerelease number", raw: "1.2.3-1", apiVersion: DoguApiVersionV3},
		{name: "empty v2 version", raw: "", apiVersion: DoguApiVersionV2, wantErr: "dogu version must not be empty"},
		{name: "empty v3 version", raw: "", apiVersion: DoguApiVersionV3, wantErr: "dogu version must not be empty"},
		{name: "empty api version", raw: "1.0.0", apiVersion: "", wantErr: "unknown dogu api version \"\""},
		{name: "unknown api version", raw: "1.0.0", apiVersion: "v4", wantErr: "unknown dogu api version \"v4\""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version, err := ParseDoguVersion(tt.raw, tt.apiVersion)

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.raw, version.String())
			assert.Equal(t, tt.apiVersion, version.ApiVersion())
		})
	}
}

func TestDoguVersion_Compare(t *testing.T) {
	tests := []struct {
		name       string
		apiVersion DoguApiVersion
		version    string
		other      string
		want       int
	}{
		{name: "v2 newer", apiVersion: DoguApiVersionV2, version: "1.2.3-5", other: "1.2.3-4", want: 1},
		{name: "v2 older", apiVersion: DoguApiVersionV2, version: "1.2.3-4", other: "1.10.0-1", want: -1},
		{name: "v2 equal", apiVersion: DoguApiVersionV2, version: "1.2.3-4", other: "1.2.3-4", want: 0},
		{name: "v3 dev version is older than release", apiVersion: DoguApiVersionV3, version: "1.0.0-dev.3", other: "1.0.0", want: -1},
		{name: "v3 release candidates are ordered", apiVersion: DoguApiVersionV3, version: "1.0.0-rc.2", other: "1.0.0-rc.1", want: 1},
		{name: "v3 ignores build metadata", apiVersion: DoguApiVersionV3, version: "1.0.0-dev.3+abc", other: "1.0.0-dev.3", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version := MustParseDoguVersion(tt.version, tt.apiVersion)
			other := MustParseDoguVersion(tt.other, tt.apiVersion)

			actual, err := version.Compare(other)

			require.NoError(t, err)
			assert.Equal(t, tt.want, actual)
		})
	}

	t.Run("v2 and v3 versions cannot be compared", func(t *testing.T) {
		v2 := MustParseDoguVersion("1.0.0-1", DoguApiVersionV2)
		v3 := MustParseDoguVersion("1.0.0", DoguApiVersionV3)

		_, err := v2.Compare(v3)

		assert.ErrorContains(t, err, "cannot compare v2 dogu version \"1.0.0-1\" with v3 dogu version \"1.0.0\"")
	})
}

func TestDoguVersion_String_keepsBuildMetadata(t *testing.T) {
	assert.Equal(t, "1.0.0-dev.3+abc", MustParseDoguVersion("1.0.0-dev.3+abc", DoguApiVersionV3).String())
}

func TestDoguVersion_comparisonShortcuts(t *testing.T) {
	older := MustParseDoguVersion("1.0.0-dev.3+abc", DoguApiVersionV3)
	newer := MustParseDoguVersion("1.0.0", DoguApiVersionV3)
	sameAsOlder := MustParseDoguVersion("1.0.0-dev.3", DoguApiVersionV3)
	v2 := MustParseDoguVersion("1.0.0-1", DoguApiVersionV2)

	assert.True(t, newer.IsNewerThan(older))
	assert.False(t, older.IsNewerThan(newer))
	assert.True(t, older.IsOlderThan(newer))
	assert.False(t, newer.IsOlderThan(older))
	assert.True(t, older.IsEqualTo(sameAsOlder))
	assert.False(t, older.IsEqualTo(newer))

	t.Run("are false for different api versions", func(t *testing.T) {
		assert.False(t, v2.IsNewerThan(older))
		assert.False(t, v2.IsOlderThan(newer))
		assert.False(t, v2.IsEqualTo(MustParseDoguVersion("1.0.0", DoguApiVersionV3)))
	})
	t.Run("are false for the zero value", func(t *testing.T) {
		assert.False(t, v2.IsEqualTo(DoguVersion{}))
		assert.False(t, DoguVersion{}.IsEqualTo(DoguVersion{}))
		assert.False(t, v2.IsNewerThan(DoguVersion{}))
		assert.False(t, DoguVersion{}.IsOlderThan(v2))
	})
}

func TestDoguVersion_Compare_zeroValue(t *testing.T) {
	_, err := DoguVersion{}.Compare(MustParseDoguVersion("1.0.0-1", DoguApiVersionV2))

	assert.ErrorContains(t, err, "cannot compare an empty dogu version")
}

func TestDoguVersion_CoreVersion(t *testing.T) {
	t.Run("returns the core version of a v2 dogu version", func(t *testing.T) {
		coreVersion, ok := MustParseDoguVersion("1.2.3-4", DoguApiVersionV2).CoreVersion()

		require.True(t, ok)
		assert.Equal(t, "1.2.3-4", coreVersion.Raw)
		assert.Equal(t, 4, coreVersion.Extra)
	})
	t.Run("has no core version for a v3 dogu version", func(t *testing.T) {
		_, ok := MustParseDoguVersion("1.2.3", DoguApiVersionV3).CoreVersion()

		assert.False(t, ok)
	})
}

func TestDoguVersion_Equal(t *testing.T) {
	v3 := MustParseDoguVersion("1.0.0-dev.3+abc", DoguApiVersionV3)

	assert.True(t, v3.Equal(MustParseDoguVersion("1.0.0-dev.3+abc", DoguApiVersionV3)))
	assert.False(t, v3.Equal(MustParseDoguVersion("1.0.0-dev.3", DoguApiVersionV3)), "build metadata must be identical")
	assert.False(t, MustParseDoguVersion("1.0.0-1", DoguApiVersionV2).Equal(MustParseDoguVersion("1.0.0-1", DoguApiVersionV3)))
	assert.True(t, DoguVersion{}.Equal(DoguVersion{}))
}

func TestDoguApiVersion_OrDefault(t *testing.T) {
	assert.Equal(t, DoguApiVersionV2, DoguApiVersion("").OrDefault())
	assert.Equal(t, DoguApiVersionV2, DoguApiVersionV2.OrDefault())
	assert.Equal(t, DoguApiVersionV3, DoguApiVersionV3.OrDefault())
}
