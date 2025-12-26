# email-campaign

## autenticação keycloak(é multitenante)
provedor de autenticação 

aqui e trabalhado o conceito machin to machin(maquina chama maquina) um sistam se autentica em outro sistema(cliente e um secret)

mudar porta caso necessario e senhas  de admin
```sh
# imagem do container = quay.io/keycloak/keycloak:21.1.1
# comando para iniciar o keycloak = start-dev
docker run --name keycloak -p 8080:8080 -e KEYCLOAK_ADMIN=admin -e KEYCLOAK_ADMIN_PASSWORD=admin quay.io/keycloak/keycloak:21.1.1 start-dev
```
- para acessar = localhost:8080 
- acessar `Administration Console`
- fazer login com usuario e senha nesse exemplo - admin e admin

- como trabalhar e configurar o keycloak vou deixar em um post aqui

##### autenticação via usuario passoword
- para fazer a autenticação via usuario e necessario ter um usuario cadastrado no keycloak 
- usuario esta com o botao de email verifica ativo
- dentro do usuario na `credentials` ter um password cadastrado , permanente
- seu cliente nao estar no formato "machine to machine" ou seja com `Capability config` off

- a rota `localhost:8080/realms/NOME_DO_REALME/protocol/openid-connect/token` 
  - para requisição `maquina a maquina` na requisição deve container
    - x-www-form-urlencoded
    - client_id = NOME_DO_CLIENTE
    - client_secret = token
    - grant_type = client_credentials
    
  - para requisição `cliente  password` na requisição deve container
    - x-www-form-urlencoded
    - grant_type = client_credentials
    - username = NOME_DO_USUARIO preveamente cadastrado no keycloak
    - password = SUA SENHA SECRETA preveamente cadastrada na aba credentials do usuario
    
  
## Run
1. renomei seu arquivo `.env.example` para `.env` e adicione as informaçoes necessarias
2. com seu `Keycloak e banco de dados` previamente configurados (usuario e etc...)
2. suba a API com `go run cmd/api/main.go`
4. suba o WORKER com `go run cmd/worker/main.go`

5. acesse as rotas com os exemplos atravez do seu client http preferido com o exemplo abaixo

[postman collection](./assets/postman/)


## Unit Tests

```sh
# simple
go test ./...

# verbose
go test -v ./...

# coverage
go test ./... -coverprofile=coverfile

go tool cover -html="coverfile"
```
