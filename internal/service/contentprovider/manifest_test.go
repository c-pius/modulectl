package contentprovider_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/kyma-project/modulectl/internal/common/types"
	"github.com/kyma-project/modulectl/internal/service/contentprovider"
	"github.com/kyma-project/modulectl/internal/service/image"
)

func TestNewManifest_NilParser(t *testing.T) {
	m, err := contentprovider.NewManifest(nil)
	require.Nil(t, m)
	require.ErrorIs(t, err, contentprovider.ErrParserNil)
}

func Test_Manifest_GetDefaultContent_ReturnsExpectedValue(t *testing.T) {
	mockParser := &mockManifestParser{}
	manifestContentProvider, err := contentprovider.NewManifest(mockParser)
	require.NoError(t, err)

	expectedDefault := `# This file holds the Manifest of your module, ` +
		`encompassing all resources installed in the cluster once the module is activated.
# It should include the Custom Resource Definition for your module's default CustomResource, if it exists.

`
	manifestGeneratedDefaultContentWithNil, _ := manifestContentProvider.GetDefaultContent(nil)
	manifestGeneratedDefaultContentWithEmptyMap, _ := manifestContentProvider.GetDefaultContent(
		make(types.KeyValueArgs),
	)

	t.Parallel()
	tests := []struct {
		name     string
		value    string
		expected string
	}{
		{
			name:     "Manifest Default Content with Nil",
			value:    manifestGeneratedDefaultContentWithNil,
			expected: expectedDefault,
		}, {
			name:     "Manifest Default Content with Empty Map",
			value:    manifestGeneratedDefaultContentWithEmptyMap,
			expected: expectedDefault,
		},
	}

	for _, testcase := range tests {
		testName := "TestCorrectContentProviderFor_" + testcase.name
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			if testcase.value != testcase.expected {
				t.Errorf("ContentProvider for '%s' did not return correct default: expected = '%s', but got = '%s'",
					testcase.name, testcase.expected, testcase.value)
			}
		})
	}
}

func TestExtractImagesFromManifest_Deployment(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			createDeployment("app", []containerSpec{
				{name: "app", image: "app:v1.0.0"},
				{name: "sidecar", image: "sidecar:v2.0.0"},
			}),
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.NoError(t, err)
	require.Len(t, images, 2)
	require.Contains(t, images, "app:v1.0.0")
	require.Contains(t, images, "sidecar:v2.0.0")
}

func TestExtractImagesFromManifest_StatefulSet(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			createStatefulSet("db", []containerSpec{
				{name: "db", image: "postgres:13"},
			}),
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.NoError(t, err)
	require.Len(t, images, 1)
	require.Contains(t, images, "postgres:13")
}

func TestExtractImagesFromManifest_InitContainers(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			createDeploymentWithInitContainers("app", []containerSpec{
				{name: "main", image: "app:v1.0.0"},
			}, []containerSpec{
				{name: "init", image: "init:v1.0.0"},
			}),
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.NoError(t, err)
	require.Len(t, images, 2)
	require.Contains(t, images, "app:v1.0.0")
	require.Contains(t, images, "init:v1.0.0")
}

func TestExtractImagesFromManifest_InvalidContainerImage_ReturnsError(t *testing.T) {
	tests := []struct {
		name          string
		img           string
		expectedError string
	}{
		{name: "empty image", img: "", expectedError: image.ErrEmptyImageURL.Error()},
		{name: "missing tag", img: "this-is-not-an-image", expectedError: image.ErrNoTagOrDigest.Error()},
		{name: "disallowed tag", img: "registry.io/app:latest", expectedError: image.ErrDisallowedTag.Error()},
		{name: "uppercase repository", img: "Nginx:1.0", expectedError: "must be lowercase"},
		{name: "truncated digest", img: "nginx@sha256:abc123", expectedError: "invalid reference format"},
		{name: "java option", img: "-XX:UseAVX=2", expectedError: "must be lowercase"},
		{name: "url", img: "http://host:8080", expectedError: "invalid reference format"},
		{name: "file path", img: "/usr/local/bin/app:1.0", expectedError: "invalid reference format"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockParser := &mockManifestParser{
				manifests: []*unstructured.Unstructured{
					createDeploymentWithEnvImages([]containerSpec{{name: "app", image: tt.img}}),
				},
			}
			manifest, _ := contentprovider.NewManifest(mockParser)

			_, err := manifest.ExtractImagesFromManifest("test.yaml", nil)

			require.ErrorContains(t, err, tt.expectedError)
		})
	}
}

func TestExtractImagesFromManifest_EnvImages(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			createDeploymentWithEnvImages([]containerSpec{
				{
					name:  "app",
					image: "app:v1.0.0",
					envVars: []envVar{
						{name: "HELPER_IMAGE", value: "helper:v1.0.0"},
						{name: "TOOL_IMAGE", value: "tool:v2.0.0"},
						{name: "ENV_VAR", value: "this-is-not-an-image"},
					},
				},
			}),
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.NoError(t, err)
	require.Len(t, images, 3)
	require.Contains(t, images, "app:v1.0.0")
	require.Contains(t, images, "helper:v1.0.0")
	require.Contains(t, images, "tool:v2.0.0")
}

func TestExtractImagesFromManifest_EnvNonImageValuesWithColon_AreIgnored(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			createDeploymentWithEnvImages([]containerSpec{
				{
					name:  "app",
					image: "app:v1.0.0",
					envVars: []envVar{
						{name: "JAVA_TOOL_OPTIONS", value: "-XX:UseAVX=2"},
						{name: "HELPER_IMAGE", value: "helper:v1.0.0"},
					},
				},
			}),
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.NoError(t, err)
	require.Len(t, images, 2)
	require.Contains(t, images, "app:v1.0.0")
	require.Contains(t, images, "helper:v1.0.0")
}

func TestExtractImagesFromManifest_EnvImageWithDisallowedTag_ReturnsError(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			createDeploymentWithEnvImages([]containerSpec{
				{
					name:  "app",
					image: "app:v1.0.0",
					envVars: []envVar{
						{name: "HELPER_IMAGE", value: "helper:latest"},
					},
				},
			}),
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	_, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.ErrorIs(t, err, image.ErrDisallowedTag)
}

func TestExtractImagesFromManifest_DisallowedTag(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			createDeployment("app", []containerSpec{
				{name: "app", image: "app:latest"},
			}),
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.Error(t, err)
	require.Nil(t, images)
	require.Contains(t, err.Error(), "image tag is disallowed")
}

func TestExtractImagesFromManifest_DuplicateImages(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			createDeployment("app1", []containerSpec{
				{name: "app1", image: "shared:v1.0.0"},
			}),
			createDeployment("app2", []containerSpec{
				{name: "app2", image: "shared:v1.0.0"},
			}),
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.NoError(t, err)
	require.Len(t, images, 1)
	require.Contains(t, images, "shared:v1.0.0")
}

func TestExtractImagesFromManifest_ParserError(t *testing.T) {
	mockParser := &mockManifestParser{
		err: errors.New("parser error"),
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.Error(t, err)
	require.Nil(t, images)
	require.Contains(t, err.Error(), "failed to parse manifest")
}

func TestExtractImagesFromManifest_EmptyContainers(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			createDeployment("app", []containerSpec{}),
			createStatefulSet("db", []containerSpec{}),
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.NoError(t, err)
	require.Empty(t, images)
}

func TestExtractImagesFromManifest_UnsupportedResourceType_IgnoresResource(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			createUnsupportedResource("Service", "my-service"),
			createUnsupportedResource("ConfigMap", "my-config"),
			createDeployment("app", []containerSpec{
				{name: "app", image: "app:v1.0.0"},
			}),
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)

	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.NoError(t, err)
	require.Len(t, images, 1)
	require.Contains(t, images, "app:v1.0.0")
}

func TestExtractImagesFromManifest_MalformedContainer(t *testing.T) {
	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{
			{
				Object: map[string]any{
					"kind": "Deployment",
					"spec": map[string]any{
						"template": map[string]any{
							"spec": map[string]any{
								"containers": []any{"not-a-map"},
							},
						},
					},
				},
			},
		},
	}
	manifest, _ := contentprovider.NewManifest(mockParser)
	images, err := manifest.ExtractImagesFromManifest("test.yaml", nil)
	require.NoError(t, err)
	require.Empty(t, images)
}

type mockManifestParser struct {
	manifests []*unstructured.Unstructured
	err       error
}

func (m *mockManifestParser) Parse(_ string) ([]*unstructured.Unstructured, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.manifests, nil
}

// test helper functions.
type containerSpec struct {
	name    string
	image   string
	envVars []envVar
}

type envVar struct {
	name  string
	value string
}

func createDeployment(name string, containers []containerSpec) *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]any{
			"kind": "Deployment",
			"metadata": map[string]any{
				"name": name,
			},
			"spec": map[string]any{
				"template": map[string]any{
					"spec": map[string]any{
						"containers": createContainers(containers),
					},
				},
			},
		},
	}
}

func createStatefulSet(name string, containers []containerSpec) *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]any{
			"kind": "StatefulSet",
			"metadata": map[string]any{
				"name": name,
			},
			"spec": map[string]any{
				"template": map[string]any{
					"spec": map[string]any{
						"containers": createContainers(containers),
					},
				},
			},
		},
	}
}

func createDeploymentWithInitContainers(
	name string,
	containers []containerSpec,
	initContainers []containerSpec,
) *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]any{
			"kind": "Deployment",
			"metadata": map[string]any{
				"name": name,
			},
			"spec": map[string]any{
				"template": map[string]any{
					"spec": map[string]any{
						"containers":     createContainers(containers),
						"initContainers": createContainers(initContainers),
					},
				},
			},
		},
	}
}

func createDeploymentWithEnvImages(containers []containerSpec) *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]any{
			"kind": "Deployment",
			"metadata": map[string]any{
				"name": "app",
			},
			"spec": map[string]any{
				"template": map[string]any{
					"spec": map[string]any{
						"containers": createContainers(containers),
					},
				},
			},
		},
	}
}

func createContainers(containers []containerSpec) []any {
	result := make([]any, 0, len(containers))
	for _, container := range containers {
		containerObj := map[string]any{
			"name":  container.name,
			"image": container.image,
		}
		if len(container.envVars) > 0 {
			envVars := make([]any, 0, len(container.envVars))
			for _, env := range container.envVars {
				envVars = append(envVars, map[string]any{
					"name":  env.name,
					"value": env.value,
				})
			}
			containerObj["env"] = envVars
		}
		result = append(result, containerObj)
	}
	return result
}

func createUnsupportedResource(kind, name string) *unstructured.Unstructured {
	return &unstructured.Unstructured{
		Object: map[string]any{
			"kind": kind,
			"metadata": map[string]any{
				"name": name,
			},
		},
	}
}

const manifestTestDigest = "sha256:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"

// Same value in a container image field (always validated) and in an env var (only image-like values are detected).
func TestExtractImagesFromManifest_ImageFieldVersusEnvValue(t *testing.T) {
	tests := []struct {
		name            string
		value           string
		imageFieldFails bool
		envDetected     bool
		envFails        bool
	}{
		{name: "tag", value: "registry.io/nginx:1.20", envDetected: true},
		{name: "digest", value: "registry.io/nginx@" + manifestTestDigest, envDetected: true},
		{name: "tag and digest", value: "registry.io/nginx:1.20@" + manifestTestDigest, envDetected: true},
		{name: "plain image name", value: "nginx", imageFieldFails: true},
		{name: "plain image name with registry", value: "registry.io/nginx", imageFieldFails: true},
		{name: "bare word", value: "true", imageFieldFails: true},
		{name: "latest tag", value: "registry.io/nginx:latest", imageFieldFails: true, envFails: true},
		{name: "main tag", value: "registry.io/nginx:main", imageFieldFails: true, envFails: true},
		{name: "http url", value: "http://host:8080", imageFieldFails: true},
		{name: "oci url", value: "oci://registry.io/nginx:1.20", imageFieldFails: true},
		{name: "scp style git url", value: "git@github.com:org/repo.git", imageFieldFails: true},
		{name: "absolute path", value: "/usr/local/bin/app", imageFieldFails: true},
		{name: "path with colon", value: "/usr/local/bin/app:1.0", imageFieldFails: true},
		{name: "windows path", value: `C:\Windows\app.exe`, imageFieldFails: true},
		{name: "java option", value: "-XX:UseAVX=2", imageFieldFails: true},
		{name: "assignment with colon", value: "KEY=value:other", imageFieldFails: true},
		{name: "uppercase repository", value: "Nginx:1.20", imageFieldFails: true},
		{name: "truncated digest", value: "nginx@sha256:abc123", imageFieldFails: true},
		{name: "empty", value: "", imageFieldFails: true},
	}

	for _, tt := range tests {
		t.Run(tt.name+" as image field", func(t *testing.T) {
			images, err := extractImages(t, containerSpec{name: "app", image: tt.value})

			if tt.imageFieldFails {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, []string{tt.value}, images)
		})

		t.Run(tt.name+" as env value", func(t *testing.T) {
			const mainImage = "registry.io/app:v1.0.0"

			images, err := extractImages(t, containerSpec{
				name:    "app",
				image:   mainImage,
				envVars: []envVar{{name: "SOME_VAR", value: tt.value}},
			})

			if tt.envFails {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)

			if tt.envDetected {
				require.ElementsMatch(t, []string{mainImage, tt.value}, images)
			} else {
				require.Equal(t, []string{mainImage}, images)
			}
		})
	}
}

func extractImages(t *testing.T, container containerSpec) ([]string, error) {
	t.Helper()

	mockParser := &mockManifestParser{
		manifests: []*unstructured.Unstructured{createDeploymentWithEnvImages([]containerSpec{container})},
	}
	manifest, err := contentprovider.NewManifest(mockParser)
	require.NoError(t, err)

	return manifest.ExtractImagesFromManifest("test.yaml", nil)
}

func TestExtractImagesFromManifest_IgnoredEnvVars(t *testing.T) {
	const (
		mainImage   = "registry.io/app:v1.0.0"
		helperImage = "registry.io/helper:v2.0.0"
		otherImage  = "registry.io/other:v3.0.0"
	)

	tests := []struct {
		name           string
		ignoredEnvVars []string
		envVars        []envVar
		expected       []string
		expectedErr    error
		expectErr      bool
	}{
		{
			name:           "not set detects every image like env value",
			ignoredEnvVars: nil,
			envVars: []envVar{
				{name: "HELPER", value: helperImage},
				{name: "OTHER", value: otherImage},
				{name: "HOST", value: "host:8080"},
				{name: "JAVA_TOOL_OPTIONS", value: "-XX:UseAVX=2"},
			},
			expected: []string{mainImage, helperImage, otherImage, "host:8080"},
		},
		{
			name:           "empty list behaves like not set",
			ignoredEnvVars: []string{},
			envVars:        []envVar{{name: "HELPER", value: helperImage}},
			expected:       []string{mainImage, helperImage},
		},
		{
			name:           "listed env vars are not treated as images",
			ignoredEnvVars: []string{"HOST"},
			envVars: []envVar{
				{name: "HELPER", value: helperImage},
				{name: "HOST", value: "host:8080"},
			},
			expected: []string{mainImage, helperImage},
		},
		{
			name:           "listed env var with a valid image is ignored too",
			ignoredEnvVars: []string{"HELPER"},
			envVars:        []envVar{{name: "HELPER", value: helperImage}},
			expected:       []string{mainImage},
		},
		{
			name:           "listed env var with a disallowed tag does not fail",
			ignoredEnvVars: []string{"GIT_REF"},
			envVars: []envVar{
				{name: "GIT_REF", value: "origin:main"},
				{name: "HELPER", value: helperImage},
			},
			expected: []string{mainImage, helperImage},
		},
		{
			name:           "unlisted env vars are still detected when the list is set",
			ignoredEnvVars: []string{"HOST"},
			envVars: []envVar{
				{name: "HOST", value: "host:8080"},
				{name: "NEW_IMAGE", value: otherImage},
			},
			expected: []string{mainImage, otherImage},
		},
		{
			name:           "unlisted env var with a disallowed tag still fails",
			ignoredEnvVars: []string{"HOST"},
			envVars: []envVar{
				{name: "HOST", value: "host:8080"},
				{name: "GIT_REF", value: "origin:main"},
			},
			expectErr:   true,
			expectedErr: image.ErrDisallowedTag,
		},
		{
			name:           "unlisted env var that is not an image is ignored",
			ignoredEnvVars: []string{"HOST"},
			envVars:        []envVar{{name: "JAVA_TOOL_OPTIONS", value: "-XX:UseAVX=2"}},
			expected:       []string{mainImage},
		},
		{
			name:           "listed env var that does not exist is ignored",
			ignoredEnvVars: []string{"MISSING"},
			envVars:        []envVar{{name: "HELPER", value: helperImage}},
			expected:       []string{mainImage, helperImage},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockParser := &mockManifestParser{
				manifests: []*unstructured.Unstructured{
					createDeploymentWithEnvImages([]containerSpec{
						{name: "app", image: mainImage, envVars: tt.envVars},
					}),
				},
			}
			manifest, err := contentprovider.NewManifest(mockParser)
			require.NoError(t, err)

			images, err := manifest.ExtractImagesFromManifest("test.yaml", tt.ignoredEnvVars)

			if tt.expectErr {
				require.ErrorIs(t, err, tt.expectedErr)

				return
			}

			require.NoError(t, err)
			require.ElementsMatch(t, tt.expected, images)
		})
	}
}
