FROM fedora:44
COPY entrypoint.sh /entrypoint.sh
RUN dnf -y install curl 'dnf-command(copr)' && dnf clean all
ENTRYPOINT ["/entrypoint.sh"]
