# Operação da Agenda Paroquial

## Implantação

O projeto Vercel usa a raiz do repositório. O frontend compila com
`npm ci --prefix frontend` e `npm run build --prefix frontend` e publica
`frontend/dist`. A função Go em `api/index.go` atende a API no mesmo domínio.
O pipeline Validation executa testes Go com o detector de corridas, build Vite,
auditoria npm e validação SQL em PostgreSQL isolado.

As migrations de produção são aplicadas separadamente no Supabase. A função
serverless inicia sem executar migrations. Os scripts em `backend/demo`
contêm fixtures exclusivas para demonstração local.

O processo Go recebe `ENVIRONMENT=production`, `APP_URL`,
`SUPABASE_URL`, `SUPABASE_PUBLISHABLE_KEY` e `DATABASE_URL`. A conexão
PostgreSQL de produção deve usar TLS com verificação do servidor e um usuário
dedicado, com privilégios separados de operações de migração. Para o pooler
transacional, configure `default_query_exec_mode=exec` na conexão do pgx.
A API de imagens usa `SUPABASE_STORAGE_KEY` exclusivamente no servidor e o
bucket privado `agenda-images`. Mantenha as credenciais sensíveis no
ambiente da Vercel e fora de builds, código, logs e clientes.

Antes de liberar a produção, verifique que o site e a API respondem, que as
rotas administrativas recusam solicitações anônimas e que perfis autorizados
conseguem trabalhar somente no seu escopo. Valide sessões e recuperação com
o provedor de e-mails e com caixas de teste dedicadas.

## Backup e recuperação

Faça backup lógico antes de alterar o schema. Guarde separadamente uma cópia
privada dos objetos do bucket e confirme que os metadados das imagens e os
objetos são da mesma data. Use armazenamento com acesso restrito e teste a
restauração em ambiente isolado. Preserve o histórico de migrations. Consulte
a política de retenção do plano Supabase do projeto antes de depender de
backups gerenciados.

## Rollback

Registre o deployment anterior e seu commit. Se o código causar regressão,
restaure a última implantação aprovada da Vercel e execute os testes de
validação. Mantenha o schema compatível durante a troca. Se houver perda ou
corrupção de dados, suspenda as escritas e valide a restauração do backup
isoladamente antes de aplicar qualquer recuperação à base ativa.
