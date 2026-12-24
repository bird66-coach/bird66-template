# The voice service's image, in two builds of one service:
#
#   docker build --target cpu -t voice:cpu voice     what CI builds and runs a session with
#   docker build --target gpu -t voice:gpu voice     what an operator's GPU host runs
#
# gpu-libs is the GPU build without its weights: its last step shows that the recogniser's
# CUDA runtime loads on the libraries torch brings, with no GPU.
#
# Every package is a wheel held to a hash, and every weight a file held to a SHA-256, at a
# revision if it is fetched and in its package's version if not (AD-28). Nothing is fetched
# when the service runs. Linux on x86-64 only.
# Unlike the instance's Dockerfile, this one's build context is its own directory.

FROM python:3.12.16-slim-trixie@sha256:df5f432ededef71dda688441d1e57f631b2427541ac6cce5cf65da41745d3f76 AS base

# HF_HUB_OFFLINE: a library that would fetch a model fails instead. TQDM_DISABLE: no progress
# bars. Compiled files are written when a package is installed, and never by the service.
# VOICE_HOST: a container's loopback is reachable by nothing, so the image listens on every
# address of the container; the GPU host's own token stands in front of it (Story 5.7).
ENV HF_HUB_OFFLINE=1 TQDM_DISABLE=1 PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1 PIP_DISABLE_PIP_VERSION_CHECK=1 PIP_ROOT_USER_ACTION=ignore \
    VOICE_WEIGHTS=/weights VOICE_HOST=0.0.0.0
RUN useradd --create-home --uid 10001 service
WORKDIR /app
EXPOSE 8081
CMD ["python", "server.py"]

FROM base AS cpu
COPY requirements-cpu.txt ./
# pip goes when it is done: the image holds what the lock names and no more.
RUN pip install --no-deps --require-hashes --only-binary :all: -r requirements-cpu.txt \
 && pip uninstall --yes pip
# Before the code, so a change to the code fetches nothing.
COPY weights.json fetch_weights.py ./
RUN python -I fetch_weights.py -installed && python -I fetch_weights.py cpu /weights
COPY server.py listen.py speak.py voice_v1.py ./
COPY voices/stock.wav voices/
# ONEDNN_JIT_PROFILE=0: on an ARM processor torch would list the code it compiles in /tmp.
ENV VOICE_DEVICE=cpu ONEDNN_JIT_PROFILE=0
USER service

FROM base AS gpu-libs
COPY requirements-gpu.txt ./
RUN pip install --no-deps --require-hashes --only-binary :all: -r requirements-gpu.txt \
 && pip uninstall --yes pip
COPY linkcheck.py ./
RUN python linkcheck.py

FROM gpu-libs AS gpu
COPY weights.json fetch_weights.py ./
RUN python -I fetch_weights.py -installed && python -I fetch_weights.py gpu /weights
COPY server.py listen.py speak.py voice_v1.py ./
COPY voices/stock.wav voices/
ENV VOICE_DEVICE=cuda ONEDNN_JIT_PROFILE=0
USER service
