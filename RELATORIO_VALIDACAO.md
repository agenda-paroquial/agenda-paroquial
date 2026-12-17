# Agenda Paroquial — relatório de validação

**Atualizado em:** 17/12/2026  
**Commit de referência:** `37bbae5f276a2a46facc7141280eea977456733b`

## Validações automatizadas concluídas

O workflow `.github/workflows/validation.yml` foi executado no GitHub Actions e terminou com sucesso no commit de referência.

| Área | Verificações | Resultado |
|---|---|---|
| Frontend | `npm ci`, `npm run build`, `npm audit --audit-level=high` | Aprovado |
| Backend Go | `go mod verify`, `go vet ./...`, build da API e do servidor, `go test -race ./...` | Aprovado |
| PostgreSQL 17 | Criação de banco efêmero de CI, execução das migrations, verificações de segurança, seed somente no banco isolado e smoke test HTTP | Aprovado |

Execução validada: https://github.com/agenda-paroquial/agenda-paroquial/actions/runs/50153339156

Uma execução anterior da mesma validação também terminou com sucesso após as alterações funcionais e documentais: https://github.com/agenda-paroquial/agenda-paroquial/actions/runs/49869067414

## O que esses testes comprovam

- O frontend compila para produção.
- O código Go passa por verificação estática, compilação e testes automatizados existentes.
- As migrations e verificações SQL executam em um PostgreSQL isolado criado pelo próprio CI.
- O smoke test da API responde no ambiente de teste e verifica rotas protegidas.

## O que esses testes NÃO comprovam

- Não comprovam que a API está hospedada e acessível publicamente.
- Não comprovam login real com provedor externo, envio de e-mail ou recuperação de senha em produção.
- Não comprovam que o domínio Vercel está apontando para uma API configurada.
- Não substituem testes E2E manuais de todas as telas, papéis e fluxos com usuários reais.
- Não comprovam persistência de uploads em um storage de produção.
- Não comprovam backups, restauração, monitoramento ou conformidade operacional LGPD.

## Pendências para produção

1. O parceiro deve revisar e assumir o backend Go e a matriz de autorização por papel, comunidade e pastoral.
2. Configurar API, autenticação e variáveis de ambiente em staging.
3. Validar login, logout, sessão após recarregar, recuperação de senha e revogação.
4. Testar CRUD de eventos, aprovações, reservas concorrentes, fila, pessoas, pastorais, configurações e auditoria.
5. Configurar CORS para o domínio Vercel e storage persistente para uploads.
6. Executar testes E2E em desktop e celular, acessibilidade por teclado e estados de erro.
7. Fazer backup e revisão independente antes de qualquer migration em banco real.

## Banco de dados e dados demonstrativos

Nenhuma operação foi realizada por esta entrega em banco remoto: não foi criado, conectado, migrado, limpo ou apagado banco de produção. O PostgreSQL usado no CI é temporário, isolado e descartado ao final da execução.

O seed em `backend/demo/000002_seed_initial_data.up.sql` contém dados fictícios e foi usado somente no banco isolado de CI. **Não executar em produção.** O rollback demonstrativo foi neutralizado porque sua versão anterior fazia exclusões amplas.

## Conclusão

A base passa nas verificações automatizadas de build, backend e banco isolado. A entrega está tecnicamente preparada para a etapa de integração, mas o sistema completo ainda não deve ser declarado operacional em produção até que os itens pendentes sejam testados em staging e aprovados.
