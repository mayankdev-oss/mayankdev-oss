<img align="right" width="23%" src="assets/portrait.svg" alt="Mayank in pixel art" />

### hey, i'm mayank

I build **LLM apps and backends** in Go and Python. Two of my projects live entirely in the terminal, which probably tells you something about me.

I’m curious about everything from training models to building agents, but I keep coming back to **transformer internals** and **inference optimization**. What does an attention head actually pick up? How much memory is the KV cache eating? Why did that first token take so long?

<br clear="right" />

## tech stack

**languages & APIs**  
[![Go](assets/stack/go.svg)](https://github.com/mayankdev-oss/termix/blob/main/internal/realtime/hub.go "Termix · WebSocket hub")
[![Python](assets/stack/python.svg)](https://github.com/gehuhaldwani/pyqs/blob/947f521fb11c3626d896c6670cd5df983f228043/scripts/ocr-trial/benchmark_kaggle.py "Python · OCR benchmark")
[![TypeScript](assets/stack/typescript.svg)](https://github.com/mayankdev-oss/great-sage/blob/main/frontend/src/Review.tsx "Photo Vault · slideshow review")
[![FastAPI](assets/stack/fastapi.svg)](https://github.com/fastapi/fastapi "FastAPI")
[![ElysiaJS](assets/stack/elysiajs.svg)](https://github.com/elysiajs/elysia "ElysiaJS")

**models & agents**  
[![PyTorch](assets/stack/pytorch.svg)](https://github.com/gehuhaldwani/pyqs/blob/947f521fb11c3626d896c6670cd5df983f228043/scripts/ocr-trial/benchmark_kaggle.py#L104 "PyTorch · GPU benchmark")
[![Transformers](assets/stack/huggingface.svg)](https://github.com/gehuhaldwani/pyqs/blob/947f521fb11c3626d896c6670cd5df983f228043/scripts/ocr-trial/benchmark_kaggle.py#L207 "Hugging Face Transformers · OCR model loading")
[![Hermes](assets/stack/hermes.svg)](https://github.com/NousResearch/hermes-agent "Hermes Agent")
[![Sarvam](assets/stack/sarvam.svg)](https://github.com/Krishna-10-7/soch-ke-batata-hoon/pull/14 "Sarvam · multilingual voice game")
[![Kaggle](assets/stack/kaggle.svg)](https://github.com/gehuhaldwani/pyqs/pull/209 "Kaggle · OCR benchmarks")

**inference & GPUs**  
[![llama.cpp](assets/stack/llamacpp.svg)](https://github.com/mayankdev-oss/fusion/blob/main/docs/setup.md "Fusion · local inference setup")
[![Ollama](assets/stack/ollama.svg)](https://github.com/mayankdev-oss/fusion/blob/main/docs/setup.md "Fusion · Ollama setup")
[![vLLM](assets/stack/vllm.svg)](https://github.com/vllm-project/vllm "vLLM")
[![SGLang](assets/stack/sglang.svg)](https://github.com/sgl-project/sglang "SGLang")
[![TensorRT-LLM](assets/stack/tensorrt.svg)](https://github.com/NVIDIA/TensorRT-LLM "NVIDIA TensorRT-LLM")
[![CUDA](assets/stack/cuda.svg)](https://github.com/gehuhaldwani/pyqs/blob/947f521fb11c3626d896c6670cd5df983f228043/scripts/ocr-trial/benchmark_kaggle.py#L104 "CUDA · Kaggle T4 benchmark")
[![ROCm](assets/stack/rocm.svg)](https://rocm.docs.amd.com/ "AMD ROCm")

**databases & search**  
[![PostgreSQL](assets/stack/postgresql.svg)](https://github.com/mayankdev-oss/termix/blob/main/internal/storage/pool.go "Termix · PostgreSQL connection pool")
[![SQLite](assets/stack/sqlite.svg)](https://github.com/mayankdev-oss/fusion/blob/main/internal/storage/db.go "Fusion · local data storage")
[![MongoDB](assets/stack/mongodb.svg)](https://www.mongodb.com/ "MongoDB")
[![Neo4j](assets/stack/neo4j.svg)](https://neo4j.com/ "Neo4j")
[![Neon](assets/stack/neon.svg)](https://neon.com/ "Neon")
[![Redis](assets/stack/redis.svg)](https://redis.io/ "Redis")
[![Pinecone](assets/stack/pinecone.svg)](https://www.pinecone.io/ "Pinecone")
[![Elasticsearch](assets/stack/elasticsearch.svg)](https://www.elastic.co/elasticsearch "Elasticsearch")

**cloud & edge**  
[![AWS](assets/stack/aws.svg)](https://aws.amazon.com/ "Amazon Web Services")
[![GCP](assets/stack/googlecloud.svg)](https://cloud.google.com/ "Google Cloud")
[![Azure](assets/stack/azure.svg)](https://azure.microsoft.com/ "Microsoft Azure")
[![Cloudflare](assets/stack/cloudflare.svg)](https://www.cloudflare.com/ "Cloudflare")

**systems & hardware**  
[![Docker](assets/stack/docker.svg)](https://github.com/mayankdev-oss/termix/blob/main/Dockerfile "Termix · container image")
[![Kubernetes](assets/stack/kubernetes.svg)](https://github.com/volcano-sh/kthena/pull/2113 "Kthena · Pod label reconciliation proposal")
[![GitHub Actions](assets/stack/githubactions.svg)](https://github.com/tektoncd/dashboard/pull/5067 "Tekton · workflow security checks")
[![Linux](assets/stack/linux.svg)](https://github.com/kovzol/aris/pull/61 "Aris · Linux Qt and WebAssembly build workflows")
[![Arch Linux](assets/stack/archlinux.svg)](https://archlinux.org/ "Arch Linux")
[![Arduino](assets/stack/arduino.svg)](https://www.arduino.cc/ "Arduino")

## things i’ve been building

**[Fusion](https://github.com/mayankdev-oss/fusion)** — Read the sources in your terminal while a local model or Groq writes up the answer. Fusion [checks every citation ID](https://github.com/mayankdev-oss/fusion/blob/main/internal/research/synthesis.go) against the sources it found. Built with Go, Bubble Tea and SQLite.

**[Photo Vault](https://github.com/mayankdev-oss/great-sage)** — I’m building an offline photo vault for Windows in Go and React. You can [find a familiar face](https://github.com/mayankdev-oss/great-sage/blob/main/internal/vault/person_search.go) without uploading the family album, then pick exactly which photos make it onto the big screen. The library stays encrypted on your PC.

**[Termix](https://github.com/mayankdev-oss/termix)** — A chat room in your terminal, built with Go, WebSockets and PostgreSQL. What happens if someone’s connection falls behind? Their [64-frame queue](https://github.com/mayankdev-oss/termix/blob/main/internal/realtime/hub.go) fills up, they disconnect, and everyone else keeps talking.

## open source

**[Kthena](https://github.com/volcano-sh/kthena/pull/2357)** got me thinking about fairness in inference queues. If two people send a request at the same time and one costs ten times as much, who goes first? I proposed factoring estimated cost into the router’s decision. I also opened a [Kubernetes controller fix](https://github.com/volcano-sh/kthena/pull/2113) for Pods whose labels change unexpectedly.

Over at **Tekton**, I wrote the [pipeline threat model](https://github.com/tektoncd/pipeline/pull/10313), added [security checks to CI](https://github.com/tektoncd/dashboard/pull/5067) and [narrowed which secrets ChatOps can access](https://github.com/tektoncd/dashboard/pull/5071).

## away from the terminal

I’m into philosophy, geopolitics and music. If you’ve got a book that changed your mind or a song you’ve had on repeat, [send it my way](mailto:mayankjos08@gmail.com). Find me on Discord as `rural_u4ban`.

<p align="center">
  <img src="assets/sword-cat.webp" width="324" alt="A kitten with a sword stands guard as a much bigger armored cat comes into view." /><br />
  <sub>my two-line fix and the entire CI pipeline behind it</sub>
</p>

<p align="center">
  <a href="https://listenbrainz.org/user/meownk/"><img src="assets/last-track.svg" width="100%" alt="Last played · album artwork and track details on ListenBrainz" /></a>
</p>
