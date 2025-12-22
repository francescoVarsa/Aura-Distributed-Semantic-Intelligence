import json
import grpc
from concurrent import futures

import requests
import processor_pb2
import processor_pb2_grpc
from sentence_transformers import SentenceTransformer
from transformers import pipeline

# Facciamo ereditare la classe da ENTRAMBI i servizi generati
class CombinedAIServicer(processor_pb2_grpc.DocumentProcessorServicer, processor_pb2_grpc.AIServicer):
    def __init__(self):
        print("Caricamento modelli in corso...")
        # Modello per Embedding (già esistente)
        self.embed_model = SentenceTransformer('all-MiniLM-L6-v2')
        
        # Nuovo modello LLM per le risposte (Phi-3)
        self.llm_pipeline = pipeline(
            "text-generation",
            model="microsoft/Phi-3-mini-4k-instruct",
            torch_dtype="auto",
            device_map="auto"
        )
        print("Tutti i modelli sono pronti!")

    # --- Metodi di DocumentProcessor ---
    def GenerateEmbeddings(self, request, context):
        # Il tuo proto dice che EmbedRequest ha solo 'content'
        text_to_embed = request.content 
        
        if not text_to_embed:
            print("Ricevuta stringa vuota per l'embedding!")
            return processor_pb2.EmbedResponse(vectors=[])

        print(f"Generando embedding per: {text_to_embed[:30]}...")
        
        # encoding -> list of floats
        embeddings_list = self.embed_model.encode(text_to_embed).tolist()
        
        # Creiamo la risposta
        response = processor_pb2.EmbedResponse()
        # Per i campi 'repeated' in Python si usa extend, non l'assegnazione =
        response.vectors.extend(embeddings_list) 
        
        return response

    def SummarizeText(self, request, context):
        summary = f"Summary of: {request.content[:20]}... [Mock]"
        return processor_pb2.SummaryResponse(summary=summary)

    # --- Nuovo Metodo del servizio AI ---
    def GenerateAnswer(self, request, context):
        context_text = "\n---\n".join(request.context)
        prompt = f"""<|system|>Sei Aura, assistente AI professionale. Rispondi in italiano.<|end|>
    <|user|>Contesto: {context_text}\nDomanda: {request.query}<|end|>
    <|assistant|>"""

        try:
            # 1. Chiamata a Ollama con stream=True
            response = requests.post(
                "http://localhost:11434/api/generate",
                json={
                    "model": "phi3",
                    "prompt": prompt,
                    "stream": True,  # CHIAVE: Chiediamo a Ollama di inviare pezzi di testo
                    "options": {
                        "temperature": 0.2,
                        "num_predict": 300
                    }
                },
                timeout=60,
                stream=True # CHIAVE: Manteniamo la connessione HTTP aperta per leggere i chunk
            )
            response.raise_for_status()

            # 2. Iteriamo sui pezzi (chunks) che arrivano da Ollama
            for line in response.iter_lines():
                if line:
                    # Ollama invia ogni parola come un oggetto JSON separato
                    chunk = json.loads(line.decode('utf-8'))
                    token = chunk.get("response", "")
                    
                    # 3. YIELD invece di RETURN
                    # Questo invia il singolo pezzetto a Go immediatamente
                    yield processor_pb2.AnswerResponse(answer=token)

                    if chunk.get("done"):
                        break

        except Exception as e:
            print(f"Errore streaming Ollama: {e}")
            # In caso di errore, inviamo un messaggio finale nello stream
            yield processor_pb2.AnswerResponse(answer="[Errore tecnico nella generazione]")

def serve():
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=10))
    servicer = CombinedAIServicer()
    
    # REGISTRIAMO ENTRAMBI I SERVIZI sullo stesso server
    processor_pb2_grpc.add_DocumentProcessorServicer_to_server(servicer, server)
    processor_pb2_grpc.add_AIServicer_to_server(servicer, server)
    
    server.add_insecure_port('[::]:50051')
    print("Aura AI Worker (Combined) avviato sulla porta 50051...")
    server.start()
    server.wait_for_termination()

if __name__ == '__main__':
    serve()