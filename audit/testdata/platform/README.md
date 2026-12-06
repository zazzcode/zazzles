# Image OS controls

The reduced `trivy-captured-*` fixtures preserve selected package and vulnerability rows
from SchemaVersion 2 exports made by Trivy 0.77.0 on 2026-12-05. The Trivy database
update was recorded at `2026-12-05T19:07:50.970129189Z`. Tests replace the original image
and config digests with fictional subject evidence. The reduced fixtures' projected finding
counts apply only to the listed packages and advisories. All four complete exports contained
additional findings.

| Docker Official image | Linux amd64 manifest digest | Control |
| --- | --- | --- |
| [Debian 12.5](https://hub.docker.com/_/debian) | `sha256:84d83b22ba6c367e143fcb7169717d87d7f484356cf9a904f5352418981a99a3` | `libgnutls30` at `3.7.9-2+deb12u2` |
| [Debian 12.7](https://hub.docker.com/_/debian) | `sha256:d83056144b2dd301730d2739635c8cbdeaaae20d6887146434184f8c060f03ce` | Backport `3.7.9-2+deb12u3` |
| [Alpine 3.19.1](https://hub.docker.com/_/alpine) | `sha256:6457d53fb065d6f250e1504b9bc42d5b6c65941d57532c072d929dd0628977d0` | `busybox` at `1.36.1-r15` |
| [Alpine 3.19.6](https://hub.docker.com/_/alpine) | `sha256:078600ccbb944bc762a06627798691a55d539185aeb9c2c33824421a5b47bf9f` | Backport `1.36.1-r19` |

`trivy-debian-vulnerable.json` uses fictional package and advisory values. It exercises
joins, coverage gaps, and omission of image configuration and unrelated scanner results.
