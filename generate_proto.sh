#!/bin/bash

# Definiamo i percorsi
PROTO_FILE="proto/processor.proto"
GO_OUT_DIR="services/orchestrator-go/proto"
PYTHON_OUT_DIR="services/ai-worker-python"

echo "🚀 Inizio generazione file gRPC..."

# 1. Creazione cartelle se non esistono
mkdir -p $GO_OUT_DIR

# 2. Generazione per GO
echo "📦 Generando file per Go..."
protoc --go_out=. --go-grpc_out=. $PROTO_FILE

# 3. Generazione per PYTHON
echo "🐍 Generando file per Python..."
VENV_PYTHON="services/ai-worker-python/venv/bin/python3"

if [ -f "$VENV_PYTHON" ]; then
    $VENV_PYTHON -m grpc_tools.protoc \
        -I./proto \
        --python_out=$PYTHON_OUT_DIR \
        --grpc_python_out=$PYTHON_OUT_DIR \
        $PROTO_FILE
else
    echo "⚠️  Venv non trovato in $VENV_PYTHON, provo con il python di sistema..."
    python3 -m grpc_tools.protoc \
        -I./proto \
        --python_out=$PYTHON_OUT_DIR \
        --grpc_python_out=$PYTHON_OUT_DIR \
        $PROTO_FILE
fi