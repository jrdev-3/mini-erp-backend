# Skill: Geração e Atualização do Swagger/OpenAPI

## Problema
As novas rotas anotadas com tags `@Router` nos handlers não aparecem automaticamente no Swagger UI (`/swagger/index.html`) apenas com `go build`, nem após o Auto-Deploy no Render caso o cache de build do Docker seja reaproveitado.

## Causa
1. O `swag init` é um comando manual de geração de código. Sem executá-lo, os arquivos `docs/docs.go`, `docs/swagger.json` e `docs/swagger.yaml` permanecem desatualizados.
2. Em deploys no Render com cache do Docker, o binário pode ser servido com a versão antiga de `docs/docs.go` mesmo após o Auto-Deploy concluir.

## Solução (Checklist Obrigatório ao Encerrar a Camada 4 de Qualquer Módulo)
1. Garantir que todos os handlers novos possuem as anotações Swagger (`@Summary`, `@Tags`, `@Security`, `@Param`, `@Success`, `@Failure`, `@Router`).
2. Regenerar a documentação com:
   ```bash
   go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/api/main.go
   ```
   *(Ou `swag init -g cmd/api/main.go` caso o CLI `swag` esteja instalado no `PATH`.)*
3. Validar a compilação:
   ```bash
   go build ./...
   ```
4. Conferir que as novas rotas constam em `docs/swagger.json` e `docs/docs.go`.
5. Commitar a pasta `docs/` atualizada e enviar para o repositório remoto.
6. Se o Swagger UI no Render não exibir as novas rotas após o Auto-Deploy:
   * No painel do Render, abrir **Manual Deploy → Clear build cache & deploy**.
   * Após concluir o deploy, atualizar o navegador com **Ctrl + F5**.
