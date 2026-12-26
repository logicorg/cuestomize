# Function Configuration Reference

This section documents all configurable fields for a Cuestomize KRM function configuration.

## KRM Function Configuration

| Field          | Type   | Description                                                               |
| -------------- | ------ | ------------------------------------------------------------------------- |
| `apiVersion`   | string | API version. Unconstrained by default (CUE model can constrain it)        |
| `kind`         | string | Kind. Unconstrained by default (CUE model can constrain it)               |
| `metadata`     | object | Standard Kubernetes metadata.                                             |
| `input`        | object | (Optional) Input sent to the model. Shape configured in the model itself. |
| `includes`     | object | (Optional) Additional resources to include in the CUE model.              |
| `remoteModule` | object | (Optional) Remote CUE module configuration (OCI or CUE registry).         |

### Metadata

The metadata field of the configuration must contain some annotations in order for `kustomize` to recognise it as a KRM function.
<br/>On top of that, Cuestomize offers some configurations options through the `.metadata` field.<br/>
All these options are documented below.

#### Annotations

`.metadata.annotations`

| Annotation                       | Description                                                                        |
| -------------------------------- | ---------------------------------------------------------------------------------- |
| `config.kubernetes.io/function`  | Contains the KRM function configuration.                                           |
| `config.cuestomize.io/validator` | If set to `"true"`, tells the function to use the CUE module for _validation_ only |
| `config.cuestomize.io/validator-warn-only` | If set to `"true"` (in validator mode), logs validation errors as warnings and returns successfully instead of failing |
| `config.cuestomize.io/prune-nulls` | If set to `"true"`, removes all fields explicitly set to `null` from the includes before passing them to CUE |

##### Annotation – `config.kubernetes.io/function`

The annotation `config.kubernetes.io/function` is the one used by kustomize to configure a KRM function ([kustomize docs](https://kubectl.docs.kubernetes.io/guides/extending_kustomize/containerized_krm_functions/#configuration)).

Its value must contains the configuration for the container that runs the KRM function.

```yaml
metadata:
  name: my-config
  annotations:
    config.kubernetes.io/function: |
      container:
        # the Cuestomize image you want to use
        image: ghcr.io/logicorg/cuestomize:latest

        # this is required to pull the CUE module from a registry
        network: true
```

> ⚠️ Passing environment variables to KRM functions is a discouraged practice (and may be removed in future kustomize versions), but is documented here for completeness. It also may be useful when developing to quickly iterate, without having to change the configuration.

The KRM function configuration also accepts environment variables to be passed to the container running the function, although that is discouraged and may be removed in future kustomize versions.

Cuestomize allows you to configure the logging level and pass the credentials for private registries through environment variables.

| Variable name       | Description                                       |
| ------------------- | ------------------------------------------------- |
| `LOG_LEVEL`         | The logging level (default: `warn`)               |
| `REGISTRY_USERNAME` | The registry to pull the CUE module from username |
| `REGISTRY_PASSWORD` | The registry to pull the CUE module from password |

##### Annotation – `config.cuestomize.io/validator`

Setting `config.cuestomize.io/validator: "true"` in the configuration annotations tells Cuestomize to use the CUE module as a validator only: it will unify the inputs and includes with the module, but it won't collect the outputs.

This is useful if you want to validate a set of manifests with some CUE constraints, e.g. ensuring that all Deployments use a particular `securityContext`, or that resources in certain namespaces has a particular label, etc.

When used in validator mode, CUE will be used to validate, instead of to generate, and the behaviour you can expect is the same as running [`cue eval` command](https://cuelang.org/docs/reference/command/cue-help-eval/).

##### Annotation – `config.cuestomize.io/validator-warn-only`

Setting `config.cuestomize.io/validator-warn-only: "true"` in the configuration annotations (together with `config.cuestomize.io/validator: "true"`) makes validator mode _warn-only_: if validation of the includes against the CUE module fails, the error is logged as a warning and the function returns the input resources successfully, instead of failing.

This is useful when you want validation to surface problems in the logs without blocking the kustomize build.

Warn-only mode only downgrades validation failures of the `includes` (the resources being validated). Errors that indicate a misconfiguration of the function itself still fail, even in warn-only mode: an `input` that does not unify with the CUE model, and non-concrete values in the unified model. The annotation has no effect when validator mode is not enabled.

##### Annotation – `config.cuestomize.io/prune-nulls`

Setting `config.cuestomize.io/prune-nulls: "true"` in the configuration annotations tells Cuestomize to remove every field explicitly set to `null` (e.g. `annotations: null`, `resources: ~`, or a key with no value) from the includes, at any depth, before passing them to the CUE model.

Kubernetes treats a `null` field the same as an unset one, but in CUE `null` is a concrete value that conflicts with most schemas (e.g. `annotations: null` does not unify with `annotations?: [string]: string`). Pruning them lets the includes unify with such schemas.

Only map fields are pruned: `null` items in lists are kept, as removing them would shift the other items' indexes. Maps left empty after pruning are kept as `{}`.

Null values inside the string maps of `v1` ConfigMaps (`data`, `binaryData`) and Secrets (`data`, `stringData`) are kept: in a string map, Kubernetes sets a key with a `null` value to `""` rather than leaving it unset, so pruning it would change its meaning. The fields themselves (e.g. `data: null`) are still pruned.

### Input

Input is an `object` whose shape depends on the CUE model you are integrating with.

The CUE model creator (yourself, or a third party) defines the shape of the input directly in the model itself.

The allowed shape and values for the `input` are entirely dependent on the CUE model constraints the model imposes.

For example, if the CUE model defines the input as:

```cue
# Input schema defined in the CUE model (each model defines their own)
input: {
    name: string
    replicas: int | *1
    region: "us-west-1" | "us-east-1" | "eu-central-1"
}
```

the `input` section of the KRM function configuration must conform to that shape:

```yaml
# valid input section
input:
  name: my-app
  replicas: 3
  region: us-west-1
```

On the other hand, the following input would be invalid, and Cuestomize would raise an error at runtime:

```yaml
# invalid input section
input:
  name: my-app
  replicas: "three" # invalid: defined as integer in the CUE model
  region: ap-southeast-1 # invalid: not one of the allowed values
```

As you can see, the `input` section is entirely dependent on the CUE model, if you change the model, the shape of the input must be updated accordingly.

### Includes

The `includes` field is the one that ties with the concept of _includes_ in Cuestomize.
Includes, in Cuestomize, are an advanced feature that allows you to forward resources from the Kustomize input stream to the CUE model, to be used as additional input.

The power lies in the ability to let CUE "infer" some values from the kustomize stream, without forcing the user to pass them explicitly through the `input` section. For example, you may want to forward the Namespace resource from the kustomize stream to the CUE model, so that the model can use the received Namespace's name to set the namespace of the generated resources, or to read and use some labels or annotations from it.

The `includes` field is a list of resource selectors, and resources matching one of the selectors will be forwarded to the CUE model in the `includes` field.

### Remote Module

| Field        | Type     | Description                                                           |
| ------------ | -------- | --------------------------------------------------------------------- |
| `auth`       | object   | _(Optional)_ Resource selector for secret containing credentials      |
| `ref`        | string   | The full OCI reference in the format `registry/repo:tag`              |
| ~`registry`~ | ~string~ | _(Deprecated)_ ~The OCI registry host (e.g., `ghcr.io`, `docker.io`)~ |
| ~`repo`~     | ~string~ | _(Deprecated)_ ~The repository path to your CUE module~               |
| ~`tag`~      | ~string~ | _(Deprecated)_ ~The tag/version to pull~                              |
| `plainHTTP`  | bool     | _(Optional)_ Whether to use plain HTTP instead of HTTPS               |

#### Auth

| Field                | Type   | Description                                                                                                |
| -------------------- | ------ | ---------------------------------------------------------------------------------------------------------- |
| `kind`               | string | _(Optional)_ Must be unspecified or `Secret`                                                               |
| `name`               | string | _(Optional)_ Name of the resource containing the credentials                                               |
| `namespace`          | string | _(Optional)_ Namespace of the resource containing the credentials (defaults to the KRM function namespace) |
| `annotationSelector` | string | _(Optional)_ Annotation selector to filter the resources                                                   |
| `labelSelector`      | string | _(Optional)_ Label selector to filter the resources                                                        |

At least one of the fields must be specified to match an auth secret in the kustomize input stream.

If multiple secrets match the provided selector, one will be chosen – with no guarantee provided on which one.

### Example

```yaml
{{#include ../../examples/simple/kustomize/krm-func.yaml}}
```
