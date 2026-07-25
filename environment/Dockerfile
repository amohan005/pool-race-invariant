FROM golang:1.22-bookworm

WORKDIR /app
COPY environment/app/ /app/

# Harbor copies this task's tests/ and solution/ directories into the
# running container (at /tests and /solution respectively) as part of its
# standard task setup -- nothing else needs to happen here. The image just
# needs a working Go toolchain, which the base image provides.

CMD ["/bin/bash"]
