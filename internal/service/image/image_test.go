package image_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kyma-project/modulectl/internal/service/image"
)

func TestIsImageReferenceCandidate_ValidImagesWithTagsAndDigests(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "valid image with tag",
			input:    "nginx:1.20",
			expected: true,
		},
		{
			name:     "valid image with digest",
			input:    "nginx@sha256:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
			expected: true,
		},
		{
			name:     "valid image with registry and tag",
			input:    "registry.io/nginx:1.20",
			expected: true,
		},
		{
			name:     "minimum length with tag",
			input:    "a:b",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := image.IsImageReferenceCandidate(tt.input)
			require.Equal(
				t,
				tt.expected,
				result,
				"IsImageReferenceCandidate(%q) = %v, want %v",
				tt.input,
				result,
				tt.expected,
			)
		})
	}
}

func TestIsImageReferenceCandidate_InvalidImages(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "too short",
			input:    "ab",
			expected: false,
		},
		{
			name:     "too long",
			input:    strings.Repeat("a", 257),
			expected: false,
		},
		{
			name:     "no tag or digest",
			input:    "nginx",
			expected: false,
		},
		{
			name:     "bare word that is a valid image name",
			input:    "true",
			expected: false,
		},
		{
			name:     "contains space",
			input:    "nginx :1.20",
			expected: false,
		},
		{
			name:     "contains tab",
			input:    "nginx\t:1.20",
			expected: false,
		},
		{
			name:     "contains newline",
			input:    "nginx\n:1.20",
			expected: false,
		},
		{
			name:     "contains carriage return",
			input:    "nginx\r:1.20",
			expected: false,
		},
		{
			name:     "java option",
			input:    "-XX:UseAVX=2",
			expected: false,
		},
		{
			name:     "assignment containing colon",
			input:    "key=value:other",
			expected: false,
		},
		{
			name:     "invalid digest",
			input:    "nginx@sha256:abc123",
			expected: false,
		},
		{
			name:     "contains protocol part",
			input:    "http://api-server.myapp.svc.cluster.local:8080",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := image.IsImageReferenceCandidate(tt.input)
			require.Equal(
				t,
				tt.expected,
				result,
				"IsImageReferenceCandidate(%q) = %v, want %v",
				tt.input,
				result,
				tt.expected,
			)
		})
	}
}

func TestParseImageInfo_ValidImagesWithTags(t *testing.T) {
	tests := []struct {
		name           string
		imageURL       string
		expectedName   string
		expectedTag    string
		expectedDigest string
	}{
		{
			name:           "simple image with tag",
			imageURL:       "nginx:1.20",
			expectedName:   "nginx",
			expectedTag:    "1.20",
			expectedDigest: "",
		},
		{
			name:           "registry with image and tag",
			imageURL:       "registry.io/nginx:1.20",
			expectedName:   "nginx",
			expectedTag:    "1.20",
			expectedDigest: "",
		},
		{
			name:           "nested registry path",
			imageURL:       "registry.io/team/nginx:1.20",
			expectedName:   "nginx",
			expectedTag:    "1.20",
			expectedDigest: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := image.ParseImageInfo(tt.imageURL)
			require.NoError(t, err, "ParseImageInfo(%q) returned unexpected error", tt.imageURL)

			assertImageInfo(t, info, tt.expectedName, tt.expectedTag, tt.expectedDigest, tt.imageURL)
		})
	}
}

func TestParseImageInfo_ValidImagesWithDigests(t *testing.T) {
	tests := []struct {
		name           string
		imageURL       string
		expectedName   string
		expectedDigest string
	}{
		{
			name:           "simple image with digest",
			imageURL:       "nginx@sha256:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
			expectedName:   "nginx",
			expectedDigest: "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
		},
		{
			name:           "registry with image and digest",
			imageURL:       "registry.io/nginx@sha256:1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			expectedName:   "nginx",
			expectedDigest: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := image.ParseImageInfo(tt.imageURL)
			require.NoError(t, err, "ParseImageInfo(%q) returned unexpected error", tt.imageURL)

			assertImageInfo(t, info, tt.expectedName, "", tt.expectedDigest, tt.imageURL)
		})
	}
}

func TestParseImageInfo_ValidImagesWithTagsAndDigests(t *testing.T) {
	imageURL := "nginx:1.20@sha256:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"
	expectedName := "nginx"
	expectedTag := "1.20"
	expectedDigest := "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"

	info, err := image.ParseImageInfo(imageURL)
	require.NoError(t, err, "ParseImageInfo(%q) returned unexpected error", imageURL)

	assertImageInfo(t, info, expectedName, expectedTag, expectedDigest, imageURL)
}

func TestParseImageInfo_InvalidImages(t *testing.T) {
	tests := []struct {
		name          string
		imageURL      string
		expectedError error
	}{
		{
			name:          "empty image URL",
			imageURL:      "",
			expectedError: image.ErrEmptyImageURL,
		},
		{
			name:          "invalid image reference",
			imageURL:      "invalid:::reference",
			expectedError: nil,
		},
		{
			name:          "no tag or digest",
			imageURL:      "nginx",
			expectedError: image.ErrNoTagOrDigest,
		},
		{
			name:          "java option is not an image",
			imageURL:      "-XX:UseAVX=2",
			expectedError: nil,
		},
		{
			name:          "bare image ID is not an image",
			imageURL:      "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := image.ParseImageInfo(tt.imageURL)
			require.Error(t, err, "ParseImageInfo(%q) expected error but got info: %+v", tt.imageURL, info)

			if tt.expectedError != nil {
				require.ErrorIs(
					t,
					err,
					tt.expectedError,
					"ParseImageInfo(%q) error = %v, want %v",
					tt.imageURL,
					err,
					tt.expectedError,
				)
			}
		})
	}
}

func TestValidateAndParseImageInfo_ValidImagesWithAllowedTags(t *testing.T) {
	tests := []struct {
		name           string
		imageURL       string
		expectedName   string
		expectedTag    string
		expectedDigest string
	}{
		{
			name:           "valid tag",
			imageURL:       "nginx:1.20",
			expectedName:   "nginx",
			expectedTag:    "1.20",
			expectedDigest: "",
		},
		{
			name:           "valid digest only",
			imageURL:       "nginx@sha256:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
			expectedName:   "nginx",
			expectedTag:    "",
			expectedDigest: "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
		},
		{
			name:           "valid tag and digest",
			imageURL:       "nginx:1.20@sha256:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
			expectedName:   "nginx",
			expectedTag:    "1.20",
			expectedDigest: "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := image.ValidateAndParseImageInfo(tt.imageURL)
			require.NoError(t, err, "ValidateAndParseImageInfo(%q) returned unexpected error", tt.imageURL)

			assertImageInfo(t, info, tt.expectedName, tt.expectedTag, tt.expectedDigest, tt.imageURL)
		})
	}
}

func TestValidateAndParseImageInfo_InvalidImagesWithDisallowedTags(t *testing.T) {
	tests := []struct {
		name          string
		imageURL      string
		expectedError error
	}{
		{
			name:          "latest tag",
			imageURL:      "nginx:latest",
			expectedError: image.ErrDisallowedTag,
		},
		{
			name:          "main tag",
			imageURL:      "nginx:main",
			expectedError: image.ErrDisallowedTag,
		},
		{
			name:          "latest tag uppercase",
			imageURL:      "nginx:LATEST",
			expectedError: image.ErrDisallowedTag,
		},
		{
			name:          "main tag mixed case",
			imageURL:      "nginx:Main",
			expectedError: image.ErrDisallowedTag,
		},
		{
			name:          "missing tag and digest - returns parse error first",
			imageURL:      "nginx",
			expectedError: image.ErrNoTagOrDigest,
		},
		{
			name:          "empty image URL",
			imageURL:      "",
			expectedError: image.ErrEmptyImageURL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := image.ValidateAndParseImageInfo(tt.imageURL)
			require.Error(t, err, "ValidateAndParseImageInfo(%q) expected error but got info: %+v", tt.imageURL, info)
			require.ErrorIs(
				t,
				err,
				tt.expectedError,
				"ValidateAndParseImageInfo(%q) error = %v, want %v",
				tt.imageURL,
				err,
				tt.expectedError,
			)
		})
	}
}

func TestIsMainOrLatestTag_ValidCases(t *testing.T) {
	tests := []struct {
		name     string
		tag      string
		expected bool
	}{
		{
			name:     "latest lowercase",
			tag:      "latest",
			expected: true,
		},
		{
			name:     "latest uppercase",
			tag:      "LATEST",
			expected: true,
		},
		{
			name:     "main lowercase",
			tag:      "main",
			expected: true,
		},
		{
			name:     "main uppercase",
			tag:      "MAIN",
			expected: true,
		},
		{
			name:     "main mixed case",
			tag:      "Main",
			expected: true,
		},
		{
			name:     "other tag",
			tag:      "v1.20",
			expected: false,
		},
		{
			name:     "empty tag",
			tag:      "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expected {
				_, err := image.ValidateAndParseImageInfo("nginx:" + tt.tag)
				require.ErrorIs(t, err, image.ErrDisallowedTag, "Expected disallowed tag error for %q", tt.tag)
			} else if tt.tag != "" {
				info, err := image.ValidateAndParseImageInfo("nginx:" + tt.tag)
				require.NoError(t, err, "Expected no error for allowed tag %q", tt.tag)
				require.Equal(t, tt.tag, info.Tag)
			}
		})
	}
}

// Test helper functions.
func assertImageInfo(
	t *testing.T,
	info *image.ImageInfo,
	expectedName, expectedTag, expectedDigest, expectedFullURL string,
) {
	t.Helper()

	require.Equal(t, expectedName, info.Name, "Name mismatch")
	require.Equal(t, expectedTag, info.Tag, "Tag mismatch")
	require.Equal(t, expectedDigest, info.Digest, "Digest mismatch")
	require.Equal(t, expectedFullURL, info.FullURL, "FullURL mismatch")
}

const testDigest = "sha256:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"

type validationOutcome int

const (
	outcomeValid validationOutcome = iota
	outcomeNoTagOrDigest
	outcomeDisallowedTag
	outcomeEmpty
	outcomeInvalidReference
)

type imageRefCase struct {
	name      string
	input     string
	candidate bool
	outcome   validationOutcome
}

var imageRefCases = []imageRefCase{
	// Valid pinned references.
	{"tag", "nginx:1.20", true, outcomeValid},
	{"tag with suffix", "nginx:1.20-alpine", true, outcomeValid},
	{"tag with underscore", "nginx:1_20", true, outcomeValid},
	{"digest", "nginx@" + testDigest, true, outcomeValid},
	{"tag and digest", "nginx:1.20@" + testDigest, true, outcomeValid},
	{"registry", "registry.io/nginx:1.20", true, outcomeValid},
	{"registry with port and path", "registry.io:5000/team/nginx:1.20", true, outcomeValid},
	{"registry with digest", "registry.io/nginx@" + testDigest, true, outcomeValid},
	{"localhost", "localhost/nginx:1.20", true, outcomeValid},
	{"localhost with port", "localhost:5000/nginx:1.20", true, outcomeValid},
	{"ipv4 registry", "1.2.3.4:5000/nginx:1.20", true, outcomeValid},
	{"ipv6 registry", "[::1]:5000/nginx:1.20", true, outcomeValid},
	{"explicit docker hub", "docker.io/library/nginx:1.20", true, outcomeValid},
	{"docker hub namespace", "migrate/migrate:v4.16.0", true, outcomeValid},

	// Valid references that are rejected by the tag policy.
	{"latest tag", "nginx:latest", true, outcomeDisallowedTag},
	{"main tag", "nginx:main", true, outcomeDisallowedTag},
	{"latest tag uppercase", "nginx:LATEST", true, outcomeDisallowedTag},
	{"latest tag with registry", "registry.io/nginx:latest", true, outcomeDisallowedTag},

	// Valid names without a tag or digest. Never candidates, but rejected as an image field.
	{"plain image name", "nginx", false, outcomeNoTagOrDigest},
	{"plain image name with registry", "registry.io/nginx", false, outcomeNoTagOrDigest},
	{"plain image name with namespace", "migrate/migrate", false, outcomeNoTagOrDigest},
	{"bare word true", "true", false, outcomeNoTagOrDigest},
	{"bare word info", "info", false, outcomeNoTagOrDigest},
	{"number", "10", false, outcomeNoTagOrDigest},
	{"version", "1.2.3", false, outcomeNoTagOrDigest},
	{"file name", "file.txt", false, outcomeNoTagOrDigest},

	// Syntactically valid references that are not necessarily images (known false positives).
	{"host and port", "host:8080", true, outcomeValid},
	{"fqdn and port", "host.svc:8080", true, outcomeValid},
	{"ipv4 and port", "1.2.3.4:8080", true, outcomeValid},
	{"time", "12:30", true, outcomeValid},
	{"digest without name", testDigest, true, outcomeValid},

	// URLs and other scheme based references.
	{"http url", "http://host:8080", false, outcomeInvalidReference},
	{"https url with image path", "https://registry.io/nginx:1.20", false, outcomeInvalidReference},
	{"oci scheme", "oci://registry.io/nginx:1.20", false, outcomeInvalidReference},
	{"docker scheme", "docker://nginx:1.20", false, outcomeInvalidReference},
	{"ftp url", "ftp://host/file", false, outcomeInvalidReference},
	{"file url", "file:///etc/passwd", false, outcomeInvalidReference},
	{"s3 url", "s3://bucket/key:1", false, outcomeInvalidReference},
	{"ssh url", "ssh://git@host/repo", false, outcomeInvalidReference},
	{"scp style git url", "git@github.com:org/repo.git", false, outcomeInvalidReference},
	{"url with credentials", "postgres://user:pw@host:5432/db", false, outcomeInvalidReference},
	{"credentials without scheme", "user:pass@host", false, outcomeInvalidReference},

	// File paths.
	{"absolute path", "/usr/local/bin/app", false, outcomeInvalidReference},
	{"absolute path with colon", "/usr/local/bin/app:1.0", false, outcomeInvalidReference},
	{"relative path with colon", "./relative/path:1.0", false, outcomeInvalidReference},
	{"parent path", "../x/y", false, outcomeInvalidReference},
	{"home path", "~/file", false, outcomeInvalidReference},
	{"windows path with slashes", "C:/dir/file", false, outcomeInvalidReference},
	{"windows path", `C:\Windows\app.exe`, false, outcomeInvalidReference},

	// Command line options, assignments and templates.
	{"java option", "-XX:UseAVX=2", false, outcomeInvalidReference},
	{"memory option", "-Xmx512m", false, outcomeInvalidReference},
	{"assignment", "key=value", false, outcomeInvalidReference},
	{"assignment with colon", "KEY=value:other", false, outcomeInvalidReference},
	{"list", "a,b:c", false, outcomeInvalidReference},
	{"shell variable", "${IMAGE}:1.0", false, outcomeInvalidReference},
	{"command substitution", "$(IMAGE):1.0", false, outcomeInvalidReference},

	// Malformed references.
	{"empty", "", false, outcomeEmpty},
	{"uppercase repository", "Nginx:1.20", false, outcomeInvalidReference},
	{"uppercase path", "registry.io/Team/nginx:1.20", false, outcomeInvalidReference},
	{"empty tag", "nginx:", false, outcomeInvalidReference},
	{"missing name", ":1.20", false, outcomeInvalidReference},
	{"digest only with at sign", "@" + testDigest, false, outcomeInvalidReference},
	{"image id", strings.Repeat("0123456789abcdef", 4), false, outcomeInvalidReference},
	{"truncated digest", "nginx@sha256:abc123", false, outcomeInvalidReference},
	{"digest without algorithm", "a@b", false, outcomeInvalidReference},
	{"tag longer than 128 characters", "nginx:" + strings.Repeat("1", 129), false, outcomeInvalidReference},
	{"leading space", " nginx:1.20", false, outcomeInvalidReference},
	{"trailing space", "nginx:1.20 ", false, outcomeInvalidReference},
	{"space before tag", "nginx :1.20", false, outcomeInvalidReference},
	{"tab before tag", "nginx\t:1.20", false, outcomeInvalidReference},
	{"newline before tag", "nginx\n:1.20", false, outcomeInvalidReference},
}

func TestImageReference_CandidateAndValidation(t *testing.T) {
	for _, tt := range imageRefCases {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.candidate, image.IsImageReferenceCandidate(tt.input),
				"IsImageReferenceCandidate(%q)", tt.input)

			_, err := image.ValidateAndParseImageInfo(tt.input)

			switch tt.outcome {
			case outcomeValid:
				require.NoError(t, err)
			case outcomeNoTagOrDigest:
				require.ErrorIs(t, err, image.ErrNoTagOrDigest)
			case outcomeDisallowedTag:
				require.ErrorIs(t, err, image.ErrDisallowedTag)
			case outcomeEmpty:
				require.ErrorIs(t, err, image.ErrEmptyImageURL)
			case outcomeInvalidReference:
				require.Error(t, err)
				require.NotErrorIs(t, err, image.ErrNoTagOrDigest)
				require.NotErrorIs(t, err, image.ErrDisallowedTag)
				require.NotErrorIs(t, err, image.ErrEmptyImageURL)
			}
		})
	}
}
