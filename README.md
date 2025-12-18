# Aura: Distributed Semantic Intelligence

Aura è un sistema di elaborazione documentale a microservizi che utilizza il Machine Learning per la ricerca semantica.

## Architettura
- **Orchestrator (Go)**: Gestisce le richieste API e il flusso dei dati.
- **AI-Worker (Python)**: Genera embeddings e processa il linguaggio naturale.
- **Communication**: gRPC per alte prestazioni.
- **Storage**: PostgreSQL con pgvector.

## Setup
In fase di sviluppo...
