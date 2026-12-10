package contentprovider

import (
	"errors"
	"fmt"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/kyma-project/modulectl/internal/common/types"
	"github.com/kyma-project/modulectl/internal/common/utils/slices"
	"github.com/kyma-project/modulectl/internal/service/image"
)

const (
	KindDeployment  = "Deployment"
	KindStatefulSet = "StatefulSet"
)

var ErrParserNil = errors.New("parser cannot be nil")

type Manifest struct {
	manifestParser types.RawManifestParser
}

func NewManifest(manifestParser types.RawManifestParser) (*Manifest, error) {
	if manifestParser == nil {
		return nil, fmt.Errorf("manifestParser must not be nil: %w", ErrParserNil)
	}
	return &Manifest{manifestParser: manifestParser}, nil
}

func (m *Manifest) GetDefaultContent(_ types.KeyValueArgs) (string, error) {
	return `# This file holds the Manifest of your module, encompassing all resources ` +
		`installed in the cluster once the module is activated.
# It should include the Custom Resource Definition for your module's default CustomResource, if it exists.

`, nil
}

// ExtractImagesFromManifest returns the images used in the manifest. Container image fields are always included.
// Every env value that is a tagged or digested image reference is included as well, except for the values of the
// env vars named in ignoredEnvVars, which are never treated as images.
func (m *Manifest) ExtractImagesFromManifest(manifestPath string, ignoredEnvVars []string) ([]string, error) {
	manifests, err := m.manifestParser.Parse(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse manifest at %q: %w", manifestPath, err)
	}

	imageSet := make(map[string]struct{})
	ignored := toSet(ignoredEnvVars)
	for _, manifest := range manifests {
		if err = extractImages(manifest, imageSet, ignored); err != nil {
			return nil, fmt.Errorf("failed to extract images from %q kind: %w", manifest.GetKind(), err)
		}
	}

	return slices.SetToSlice(imageSet), nil
}

func extractImages(manifest *unstructured.Unstructured, imageSet, ignored map[string]struct{}) error {
	kind := manifest.GetKind()
	if kind != KindDeployment && kind != KindStatefulSet {
		return nil
	}

	podSpec := []string{"spec", "template", "spec"}

	if err := extractFromContainers(manifest, imageSet, ignored, append(podSpec, "containers")...); err != nil {
		return fmt.Errorf("failed to extract from containers: %w", err)
	}

	if err := extractFromContainers(manifest, imageSet, ignored, append(podSpec, "initContainers")...); err != nil {
		return fmt.Errorf("failed to extract from initContainers: %w", err)
	}

	return nil
}

func extractFromContainers(
	manifest *unstructured.Unstructured,
	imageSet, ignored map[string]struct{},
	path ...string,
) error {
	containers, found, _ := unstructured.NestedSlice(manifest.Object, path...)
	if !found {
		return nil
	}

	for _, container := range containers {
		containerMap, ok := container.(map[string]any)
		if !ok {
			continue
		}

		// The image field must always be a valid image reference, so it is validated without the candidate check.
		if img, found, _ := unstructured.NestedString(containerMap, "image"); found {
			if _, err := image.ValidateAndParseImageInfo(img); err != nil {
				return fmt.Errorf("invalid img %q in %v: %w", img, path, err)
			}
			imageSet[img] = struct{}{}
		}

		if err := extractFromEnv(containerMap, imageSet, ignored); err != nil {
			return fmt.Errorf("extracting env images failed: %w", err)
		}
	}

	return nil
}

// extractFromEnv adds the images found in the env vars of a container. Env vars named in ignored are skipped.
// Of the remaining ones, every value that looks like an image reference must be a valid image reference.
func extractFromEnv(container map[string]any, imageSet, ignored map[string]struct{}) error {
	envVars, found, _ := unstructured.NestedSlice(container, "env")
	if !found {
		return nil
	}

	for _, envVar := range envVars {
		envMap, ok := envVar.(map[string]any)
		if !ok {
			continue
		}

		if name, _, _ := unstructured.NestedString(envMap, "name"); isIgnored(ignored, name) {
			continue
		}

		value, found, _ := unstructured.NestedString(envMap, "value")
		if !found || !image.IsImageReferenceCandidate(value) {
			continue
		}

		if _, err := image.ValidateAndParseImageInfo(value); err != nil {
			return fmt.Errorf("invalid image %q in env var: %w", value, err)
		}
		imageSet[value] = struct{}{}
	}

	return nil
}

func isIgnored(ignored map[string]struct{}, name string) bool {
	_, found := ignored[name]

	return found
}

func toSet(values []string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))
	for _, v := range values {
		set[v] = struct{}{}
	}

	return set
}
