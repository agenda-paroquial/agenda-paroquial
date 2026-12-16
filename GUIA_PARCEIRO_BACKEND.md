# Guia de passagem técnica — Agenda Paroquial

Este documento é para o desenvolvedor que assumirá o backend. O objetivo é conectar o frontend existente sem refazer a interface e sem executar dados fictícios em produção.

## Arquitetura atual

- Frontend: React 18 + TypeScript + Vite + Tailwind.
- Backend: Go + Gin + pgx.
- Persistência prevista: PostgreSQL; há também scripts de privilégios/armazenamento Supabase.
- Frontend chama a API em `/api/v1`.
- Configuração de origem: `VITE_API_BASE_URL` (somente domínio/origem, sem `/api/v1`).
- Fuso de negócio: `America/Sao_Paulo`.

## Como executar o frontend localmente

Requisitos: Node.js compatível com a versão definida no projeto e npm.

```bash
cd frontend
npm ci
npm run dev
```

O Vite usa proxy local para `/api` e `/uploads` apontando para `http://localhost:8080`.

Para validar o bundle:

```bash
npm run build
npm run preview
```

## Contrato de integração

Cliente central: `frontend/src/services/api.ts`.

A URL final é construída como:

```
VITE_API_BASE_URL + /api/v1 + endpoint
```

Exemplo de configuração local/deploy:

```env
VITE_API_BASE_URL=https://api.seu-dominio.com
```

Não colocar barra final, caminho `/api/v1`, senha, JWT secret, chave privada, Meta secret ou credencial de banco em variável `VITE_*`. Tudo que começa com `VITE_` pode ficar visível no JavaScript do navegador.

### Endpoints já consumidos pelo frontend

- Auth: `POST /auth/login`, `POST /auth/logout`, `GET /auth/me`, `POST /auth/recuperar-senha`, `POST /auth/definir-senha`.
- Público: `GET /public/parish`, `/public/communities`, `/public/pastorals`, `/public/event-types`, `/public/events`, `/public/spaces`.
- Administração: `/dashboard/metrics`, `/events`, `/approvals`, `/reservations`, `/waitlist`, `/people`, `/pastorals`, `/users`, `/audit-logs`, `/settings`, `/social`.

O roteador Go deve ser a fonte de verdade. Comparar cada método, payload, status HTTP e DTO com `api.ts`; não presumir que todos os métodos do cliente já tenham endpoint correspondente ou permissão correta.

## Ordem recomendada de trabalho

1. Ler `ARCHITECTURE.md`, `BUSINESS_RULES.md`, `OPERACAO.md` e `backend/server/router.go`.
2. Fechar a matriz de papéis e escopo (administrador, coordenador, suplente e usuário comum). Implementar autorização no servidor e testes negativos.
3. Confirmar autenticação Supabase e o contrato de token/resposta do frontend.
4. Revisar migrations estruturais em `backend/migrations` e políticas em `supabase/migrations`. Fazer backup antes de qualquer alteração em banco existente.
5. Manter `backend/demo/000002_seed_initial_data.up.sql` fora da produção. Ele contém dados ilustrativos. Não executar o rollback demonstrativo: foi neutralizado porque apagava registros de várias tabelas.
6. Implementar/validar operações de eventos, aprovação, reservas concorrentes, fila e trilha de auditoria.
7. Configurar CORS com a origem exata da Vercel e validar imagens/uploads com armazenamento persistente.
8. Rodar os testes, conferir logs sem dados sensíveis e integrar a API ao frontend via `VITE_API_BASE_URL`.

## Vercel — conta do proprietário do projeto

A Vercel deve publicar o frontend, não o servidor Go:

- Repositório: `agenda-paroquial/agenda-paroquial`
- Branch de produção: `main`
- Root Directory: `frontend`
- Framework Preset: `Vite`
- Install Command: `npm install` (ou `npm ci`, se configurado)
- Build Command: `npm run build`
- Output Directory: `dist`
- Environment Variable: `VITE_API_BASE_URL` = origem HTTPS da API Go, sem `/api/v1`.

Após salvar a variável, fazer novo deploy para reconstruir o frontend. Variáveis Vite são incorporadas durante o build.

## Backend fora da Vercel

O backend Go deve ser implantado em serviço que execute processo Go/container e tenha conectividade estável com PostgreSQL. Configurar no ambiente do backend, nunca no frontend: `DATABASE_URL`, `JWT_SECRET` quando aplicável, `SUPABASE_URL`, `SUPABASE_PUBLISHABLE_KEY`, `APP_URL`, `ENVIRONMENT=production`, diretório de upload persistente e credenciais Meta quando aprovadas.

O projeto tem um handler serverless Go, mas isso não significa que a API esteja automaticamente funcional na Vercel: exige variáveis de ambiente, banco acessível, autenticação e configuração de runtime corretas. A entrega atual recomenda manter o frontend estático separado até que o parceiro valide a API.

## Checklist rápido de deploy

1. Fazer PR do backend e aguardar CI verde.
2. Configurar API e banco em staging.
3. Validar `/health` e endpoints públicos.
4. Configurar `VITE_API_BASE_URL` na Vercel (Production e Preview conforme necessidade).
5. Publicar e testar agenda, login, permissões, operações administrativas e erros de rede.
6. Só promover a produção depois dos critérios de `AUDITORIA_ENTREGA.md`.
