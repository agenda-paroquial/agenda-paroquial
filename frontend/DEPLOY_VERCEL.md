# Publicação do frontend na Vercel (plano Hobby)

Este repositório contém frontend React/Vite e backend Go. Para a primeira publicação gratuita, o projeto Vercel deve publicar **somente o frontend** como site estático. O backend não é publicado por esta configuração.

## Configuração do projeto na Vercel

- Git repository: `agenda-paroquial/agenda-paroquial`
- Production branch: `main`
- Root Directory: `frontend`
- Framework Preset: `Vite`
- Build Command: `npm run build`
- Output Directory: `dist`
- Install Command: `npm install`

O arquivo `frontend/vercel.json` mantém o roteamento do React Router em recarregamentos e adiciona cabeçalhos básicos de segurança.

## Variável de ambiente

A aplicação usa `VITE_API_BASE_URL` como origem pública da API. Configure-a nas variáveis do projeto Vercel quando o backend Go estiver hospedado.

Exemplo:
```env
VITE_API_BASE_URL=https://api.exemplo.com
```

A aplicação acrescenta automaticamente `/api/v1`. Não inclua esse sufixo na variável.

Enquanto a variável estiver vazia, o frontend chama `/api/v1` no mesmo domínio. Isso só funcionará quando a API também estiver publicada nesse domínio. Na publicação frontend-only inicial, chamadas que dependem do backend podem falhar até que a API seja hospedada.

## CORS no backend

Quando a API estiver em outro domínio, o backend Go deverá permitir a origem exata do domínio Vercel de produção e os domínios de preview realmente utilizados. Deve aceitar os métodos HTTP necessários e os cabeçalhos `Authorization` e `Content-Type`. Não use curingas com credenciais.

## Importante

- Não coloque segredos, senha de banco, JWT secret ou chave `service_role` em variáveis `VITE_*`: elas são incorporadas ao JavaScript público.
- A Vercel Hobby publica o frontend estático; esta configuração não implanta o serviço Go.
- O arquivo `/vercel.json` da raiz pertence à configuração de implantação conjunta já existente. Ao usar `frontend` como Root Directory, a Vercel utiliza `frontend/vercel.json` para este projeto.
- O deploy do frontend não significa que autenticação, eventos, reservas e demais operações da API estejam operacionais. Esses fluxos dependem do backend e do banco configurados.
