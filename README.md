# Agenda Paroquial

Aplicação web para publicação da agenda paroquial e gestão administrativa de eventos, comunidades, pastorais, reservas e participantes.

## Situação da entrega

O frontend React/TypeScript está preparado para publicação estática na Vercel e para consumir uma API Go separada. A aplicação completa **não deve ser considerada produção** até que backend, autenticação, banco, permissões, uploads e integração tenham sido configurados e testados.

- [Auditoria da entrega](./AUDITORIA_ENTREGA.md)
- [Guia de passagem para o desenvolvedor do backend e publicação na Vercel](./GUIA_PARCEIRO_BACKEND.md)
- [Arquitetura](./ARCHITECTURE.md)
- [Regras de negócio](./BUSINESS_RULES.md)
- [Operação](./OPERACAO.md)
- [Configuração Vercel do frontend](./frontend/DEPLOY_VERCEL.md)

## Tecnologias

- Frontend: React, TypeScript, Vite, Tailwind CSS, React Router.
- Backend: Go, Gin, pgx.
- Persistência planejada: PostgreSQL, com scripts de políticas/integração Supabase no repositório.

## Rodar o frontend

Requisitos: Node.js e npm compatíveis com o projeto.

```bash
cd frontend
npm ci
npm run dev
```

Build de produção:

```bash
npm run build
npm run preview
```

## Configurar API

Copie `frontend/.env.example` para `.env.local` e informe a origem HTTPS do backend:

```env
VITE_API_BASE_URL=https://api.seu-dominio.com
```

A aplicação acrescenta `/api/v1`. Não inclua esse sufixo na variável. O backend deve permitir CORS para a origem exata do site.

## Publicação na Vercel

Configure o projeto Vercel para publicar apenas `frontend`:

- Root Directory: `frontend`
- Framework: Vite
- Install: `npm install` (ou `npm ci`)
- Build: `npm run build`
- Output: `dist`

O deploy estático não publica a API Go. Siga [frontend/DEPLOY_VERCEL.md](./frontend/DEPLOY_VERCEL.md) e [GUIA_PARCEIRO_BACKEND.md](./GUIA_PARCEIRO_BACKEND.md).

## Banco de dados e dados demonstrativos — atenção

Nenhum banco foi criado, conectado, limpo ou apagado por esta entrega. Não há autorização para aplicar scripts em banco remoto.

O arquivo `backend/demo/000002_seed_initial_data.up.sql` contém registros fictícios/demonstrativos, incluindo pessoas, e-mails, endereços e usuários de exemplo. **Não execute em produção.** O arquivo de rollback demonstrativo foi neutralizado para não apagar dados acidentalmente. Revise as migrations e faça backup antes de qualquer operação em banco existente.

## Testes

O CI do repositório executa validações de build do frontend, validações Go e testes de banco em ambiente isolado. Isso não substitui os testes de integração em ambiente de staging com a API, autenticação e banco reais.
