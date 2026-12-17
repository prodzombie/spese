FROM scratch
COPY bin/spese-linux /spese
USER 65532:65532
ENTRYPOINT ["/spese"]
