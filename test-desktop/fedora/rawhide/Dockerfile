FROM fedora:rawhide
COPY entrypoint.sh /entrypoint.sh
RUN dnf -y install curl 'dnf-command(copr)' && dnf clean all
ENTRYPOINT ["/entrypoint.sh"]
