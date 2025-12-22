package client

import (
	"context"

	pb "github.com/francescoVarsa/aura/orchestrator/proto"
	"github.com/francescoVarsa/aura/orchestrator/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewAIClient(addr string) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return conn, nil
}

func GetVectorFromPython(query string, aiEngineConn *grpc.ClientConn) (string, error) {
	// 1. Chiamata gRPC al worker Python per avere l'embedding
	client := pb.NewDocumentProcessorClient(aiEngineConn)
	resp, err := client.GenerateEmbeddings(context.Background(), &pb.EmbedRequest{
		Content: query,
	})
	if err != nil {
		return "", err
	}

	// 2. Trasformiamo la slice di float [0.1, 0.2...] in una stringa "[0.1, 0.2...]"
	// che pgvector può capire come tipo VECTOR
	return utils.FormatVector(resp.Vectors), nil
}
