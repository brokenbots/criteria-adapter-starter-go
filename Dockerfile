# Optional: opt into shipping a runnable container image.
#
# By default this starter publishes an artifact-only OCI package (the single Go
# binary) and does NOT build an image. To add one, build and push this image
# from your own CI (uncomment below), then record it on the published artifact
# by either adding `image: ghcr.io/you/your-adapter:<version>` to the
# `brokenbots/publish-adapter` action (see its `image` input) or passing
# `criteria adapter publish … --image <ref>` locally.
#
# FROM gcr.io/distroless/static-debian12
# COPY out/adapter /usr/local/bin/adapter
# ENTRYPOINT ["/usr/local/bin/adapter"]
