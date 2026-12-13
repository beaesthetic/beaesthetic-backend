# deploy

Helm charts for the **new cluster** (`core/` + `cluster/` in beaesthetic-infra). They are copies of `<service>/helm`
with the Kubernetes object names cleaned up (no `-v2` suffix) and RabbitMQ at `rabbitmq` instead of `rabbitmq-v2`.
The Docker image repositories are unchanged.

The old charts in `<service>/helm` keep serving the old cluster until the cutover. After the cutover the old charts
and this note are removed, and these charts stay (move them back under `<service>/helm` if you prefer).

`release-please` bumps `appVersion` and `image.tag` in both places, so the two copies do not drift on versions.
Anything else changed in a service chart must be changed in both until the cutover.

`deploy/argocd` holds the AppProject and the ApplicationSet of the new cluster (one Application per service). The
infra repo only has to point one Application at this folder. The old cluster keeps using `argocd/`.
