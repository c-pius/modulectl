# Image Detection in Manifests

`modulectl create` collects images from Deployments and StatefulSets (`containers` and `initContainers`) in the module manifest. Each image must be a pinned reference of the form `name[:tag][@digest]` with a tag or a digest. The tags `latest` and `main` are rejected.

## Where Images Are Detected

| Source | Rule |
|---|---|
| Container `image` field | Always validated. A missing tag or digest, an invalid reference, or an empty value fails the command. |
| Container `env` values | Only values that parse as an image reference **with a tag or digest** are treated as images and validated. All other values are ignored. |

## Limitations for Env Values

Env values are free text, and a bare name such as `true` or `nginx` is also a valid image name. Values without a tag or digest are therefore never treated as images. An unpinned image in an env var, for example `HELPER_IMAGE=nginx`, is not reported. Values such as `-XX:UseAVX=2` are not valid references and are ignored.

Env var names are not used for detection, to stay compatible with existing modules.

### Values That Look Like Images

A value that fits `name:tag` is treated as an image, even if it is not one. Examples are `host:8080` and `12:30`. Such a value is added to the image list of the module.

If the tag of such a value is `latest` or `main`, the command fails with the error `image tag is disallowed`. Only lowercase names are affected. Examples:

- `origin:main` (a Git remote and branch)
- `release:latest` (a release channel)
- `stable:latest` (a profile name)

> **NOTE:** To avoid the failure, change the env value so that it no longer fits `name:tag`, for example, `origin/main`.
