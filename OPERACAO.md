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
dedicado, com privilégios separados de operações de migração. Configure
`SUPABASE_DB_CA` com o PEM do certificado raiz oficial do projeto, obtido na
seção SSL Configuration do Supabase, mantendo `sslmode=verify-full`. Para o pooler
transacional, configure `default_query_exec_mode=exec` na conexão do pgx.
A API de imagens usa a chave publicável e a sessão do administrador para acessar
o bucket privado `agenda-images`. As políticas conferem o vínculo, o perfil ativo
e a sessão. Mantenha as credenciais sensíveis no ambiente da Vercel e fora
de builds, código, logs e clientes.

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


## Convite e recuperação

Em Authentication → URL Configuration, configure Site URL com o domínio
aprovado para produção. Em Authentication → Emails, aplique os modelos
`supabase/templates/invite.html` e `supabase/templates/recovery.html` aos
e-mails de convite e redefinição. Mantenha a confirmação de e-mail habilitada
e desative o cadastro aberto. Para convidar o primeiro administrador, use
Authentication → Users → Add user → Send invitation. Vincule o UUID desse
usuário de autenticação a um único registro ativo da aplicação com a função
administrativa antes de a pessoa aceitar o convite.

Os links guardam o código de uso único no fragmento da URL. O backend
verifica o código com o Supabase e define a senha sem entregar ao navegador
o token temporário recebido durante a verificação. O provedor de e-mail
precisa entregar mensagens ao domínio do destinatário para validar o fluxo.
