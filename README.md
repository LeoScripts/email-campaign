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
