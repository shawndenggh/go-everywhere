FROM arigaio/atlas:1.3.0

WORKDIR /workspace

COPY atlas.hcl ./atlas.hcl
COPY migrations/atlas.sum migrations/*.sql ./migrations/

USER 65532:65532

CMD ["migrate", "apply", "--env", "prod", "--lock-timeout", "60s"]
