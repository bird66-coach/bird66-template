"""Shows that the recogniser's CUDA runtime loads on the CUDA libraries torch brings.

The GPU image runs two packages built apart: torch 2.6.0, whose wheels bring CUDA 12.4 and
cuDNN 9.1, and onnxruntime-gpu 1.24.4, which brings none and names six of them. This opens
the runtime's CUDA part, which fails if one library is missing or of another major version.
It needs no GPU and no driver. It is the last step of the image's gpu-libs stage, so a version
that does not fit fails the build. Whether it runs on a GPU, only a GPU shows.
"""

import ctypes
import pathlib
import re

import torch  # first: it loads the CUDA libraries from its own wheels
import onnxruntime

onnxruntime.preload_dlls()
part = pathlib.Path(onnxruntime.__file__).parent / "capi"
ctypes.CDLL(str(part / "libonnxruntime_providers_shared.so"), mode=ctypes.RTLD_GLOBAL)
ctypes.CDLL(str(part / "libonnxruntime_providers_cuda.so"))

# What was opened, and from where. Each must come from a wheel, and once: two copies of one
# library in a process is what a second CUDA version would look like.
WANT = ("libcublas.so.12", "libcublasLt.so.12", "libcurand.so.10", "libcufft.so.11", "libcudart.so.12", "libcudnn.so.9")
mapped = {line.split()[-1] for line in open("/proc/self/maps") if ".so" in line}
bad = False
for name in WANT:
    found = sorted(p for p in mapped if re.sub(r"[.-][0-9a-f]{8}(?=\.so)", "", pathlib.Path(p).name).startswith(name))
    print(f"linkcheck: {name}: {', '.join(found) or 'NOT LOADED'}")
    bad = bad or len(found) != 1 or "site-packages" not in found[0]
if bad:
    raise SystemExit("linkcheck: a CUDA library is missing, doubled, or not from a wheel")
print(f"linkcheck: onnxruntime {onnxruntime.__version__} opens its CUDA part on torch {torch.__version__}'s libraries")
