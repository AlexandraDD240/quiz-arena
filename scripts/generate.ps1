New-Item -ItemType Directory -Force -Path ".\quiz-service\internal\pb\swagger" | Out-Null
New-Item -ItemType Directory -Force -Path ".\match-service\internal\pb\swagger" | Out-Null

protoc -I ./api -I ./api/google/api `
  --go_out=./quiz-service/internal/pb --go_opt=paths=source_relative `
  --go-grpc_out=./quiz-service/internal/pb --go-grpc_opt=paths=source_relative `
  --grpc-gateway_out=./quiz-service/internal/pb --grpc-gateway_opt=paths=source_relative `
  --openapiv2_out=./quiz-service/internal/pb/swagger --openapiv2_opt=logtostderr=true `
  ./api/quiz_api/quiz.proto

protoc -I ./api -I ./api/google/api `
  --go_out=./match-service/internal/pb --go_opt=paths=source_relative `
  --go-grpc_out=./match-service/internal/pb --go-grpc_opt=paths=source_relative `
  ./api/quiz_api/quiz.proto

protoc -I ./api -I ./api/google/api `
  --go_out=./match-service/internal/pb --go_opt=paths=source_relative `
  --go-grpc_out=./match-service/internal/pb --go-grpc_opt=paths=source_relative `
  --grpc-gateway_out=./match-service/internal/pb --grpc-gateway_opt=paths=source_relative `
  --openapiv2_out=./match-service/internal/pb/swagger --openapiv2_opt=logtostderr=true `
  ./api/match_api/match.proto
