# deploy

Helm charts of the services (appointment, customer, notification, identity-service) and the River UI manifests, as
deployed by the cluster in `core/` + `cluster/` of beaesthetic-infra.

`release-please` bumps `appVersion` and `image.tag` here, and Renovate keeps the deployed images up to date.

`deploy/argocd` holds the AppProject and the ApplicationSet (one Application per service). The infra repo only has to
point one Application at this folder.
