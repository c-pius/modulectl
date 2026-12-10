package image

import (
	"errors"
	"fmt"
	"strings"

	"github.com/distribution/reference"
)

const (
	latestTag = "latest"
	mainTag   = "main"
)

var (
	ErrEmptyImageURL   = errors.New("empty image URL")
	ErrNoTagOrDigest   = errors.New("no tag or digest found")
	ErrMissingImageTag = errors.New("image is missing a tag")
	ErrDisallowedTag   = errors.New("image tag is disallowed (latest/main)")
)

type ImageInfo struct {
	Name    string
	Tag     string
	Digest  string
	FullURL string
}

// IsImageReferenceCandidate reports whether the value is a tagged or digested image reference, i.e. it parses as
// name[:tag][@digest] and has a tag or digest. It does not check the tag policy (see ValidateAndParseImageInfo).
// Values without a tag or digest are not candidates, because free text such as "true" is also a valid image name.
func IsImageReferenceCandidate(value string) bool {
	_, err := ParseImageInfo(value)

	return err == nil
}

// ValidateAndParseImageInfo validates the image URL and parses it into ImageInfo.
func ValidateAndParseImageInfo(imageURL string) (*ImageInfo, error) {
	info, err := ParseImageInfo(imageURL)
	if err != nil {
		return nil, err
	}

	if info.Tag == "" && info.Digest == "" {
		return nil, fmt.Errorf("%w: %q", ErrMissingImageTag, imageURL)
	}

	if info.Tag != "" && isMainOrLatestTag(info.Tag) {
		return nil, fmt.Errorf("%w: %q", ErrDisallowedTag, info.Tag)
	}

	return info, nil
}

// ParseImageInfo parses image reference and extracts all components.
func ParseImageInfo(imageURL string) (*ImageInfo, error) {
	if imageURL == "" {
		return nil, fmt.Errorf("failed to parse image reference: %w", ErrEmptyImageURL)
	}

	ref, err := reference.ParseNormalizedNamed(imageURL)
	if err != nil {
		return nil, fmt.Errorf("invalid image reference: %w", err)
	}

	parts := strings.Split(ref.Name(), "/")

	info := &ImageInfo{
		Name:    parts[len(parts)-1],
		FullURL: imageURL,
	}

	switch refType := ref.(type) {
	case reference.Tagged:
		info.Tag = refType.Tag()
		if digested, ok := refType.(reference.Digested); ok {
			info.Digest = strings.TrimPrefix(digested.Digest().String(), "sha256:")
		}
	case reference.Digested:
		info.Digest = strings.TrimPrefix(refType.Digest().String(), "sha256:")
	default:
		return nil, fmt.Errorf("no tag or digest found in %s: %w", imageURL, ErrNoTagOrDigest)
	}

	return info, nil
}

func isMainOrLatestTag(tag string) bool {
	switch strings.ToLower(tag) {
	case latestTag, mainTag:
		return true
	default:
		return false
	}
}
