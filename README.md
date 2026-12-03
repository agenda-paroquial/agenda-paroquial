# Sistema de Gestão e Agenda Paroquial

Sistema web completo e funcional desenvolvido para gerenciamento de uma **Paróquia Católica**, suas **comunidades/igrejas**, **pastorais**, **participantes (Cadastro Único LGPD)**, **eventos com aprovação administrativa**, **reservas de espaços físicos com prevenção de conflitos e fila de espera**, e **divulgação oficial nas redes sociais**.

---

## 1. Tecnologias Utilizadas

- **Frontend**: React 18 com TypeScript, Tailwind CSS, Lucide Icons, Date-Fns.
- **Backend**: Go (GoLang 1.22+) com Gin Framework, arquitetura em camadas (Repository, Service, Handler, Middleware).
- **Banco de Dados**: PostgreSQL 16+ com transações ACID, bloqueio de linha pessimista (`FOR UPDATE`) e migrações versionadas.
- **Autenticação**: Google OAuth 2.0 / OpenID Connect + Sessões JWT assinadas (HMAC-SHA256) + Seletor ágil de papéis de teste em desenvolvimento.
- **Documentação de API**: Swagger / OpenAPI 3.0 (`backend/docs/openapi.yaml`).
- **Ambiente de Implantação**: Docker Compose orquestrando Banco de Dados, Backend e Frontend.
- **Fuso Horário Padrão**: `America/Sao_Paulo`.

---

## 2. Estrutura do Projeto

```text
projeto_agenda_paroquial/
├── docker-compose.yml              # Orquestração de containers (PostgreSQL, Go, React Nginx)
├── .env.example                    # Exemplo completo de variáveis de ambiente
├── ARCHITECTURE.md                 # Especificação técnica da arquitetura e modelo relacional
├── BUSINESS_RULES.md               # Documentação detalhada das regras de negócio
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go             # Ponto de entrada do servidor Go
│   ├── internal/
│   │   ├── audit/                  # Sistema de auditoria imutável
│   │   ├── auth/                   # JWT e autenticação Google
│   │   ├── config/                 # Carregamento de variáveis de ambiente
│   │   ├── database/               # Conexão PostgreSQL e runner de migrations
│   │   ├── handlers/               # Controladores HTTP REST
│   │   ├── middleware/             # Middlewares (Auth, RBAC, CORS, RequestLogger)
│   │   ├── models/                 # Modelos de domínio e DTOs
│   │   ├── repository/             # Consultas SQL e controle transacional
│   │   ├── services/               # Regras de negócio (Google Calendar, Meta API)
│   │   └── uploads/                # Upload e validação de imagens com MIME sniffing
│   ├── migrations/
│   │   ├── 000001_init_schema.up.sql
│   │   ├── 000001_init_schema.down.sql
│   │   ├── 000002_seed_initial_data.up.sql
│   │   └── 000002_seed_initial_data.down.sql
│   ├── tests/
│   │   └── business_rules_test.go  # Testes automatizados de aprovação, conflitos e lembretes
│   ├── docs/
│   │   └── openapi.yaml            # Especificação OpenAPI 3.0 Swagger
│   ├── Dockerfile
│   └── go.mod
└── frontend/
    ├── src/
    │   ├── components/             # Navbar, Footer, Calendário Mensal, Modal de Evento
    │   ├── contexts/               # AuthContext e ToastContext
    │   ├── pages/
    │   │   ├── public/             # HomePage, Comunidades, Pastorais
    │   │   └── admin/              # Dashboard, Eventos, Aprovações, Reservas, Fila, Pessoas, etc.
    │   ├── services/               # Cliente HTTP tipado
    │   └── types/                  # Interfaces TypeScript
    ├── Dockerfile
    ├── nginx.conf
    └── package.json
```

---

## 3. Instruções de Instalação e Execução

### Opção A — Execução via Docker Compose (Recomendado)

1. **Clone ou navegue até a pasta do projeto**:
   ```bash
   cd projeto_agenda_paroquial
   ```

2. **Crie o arquivo de ambiente a partir do exemplo**:
   ```bash
   cp .env.example .env
   ```

3. **Inicie todos os serviços com o Docker Compose**:
   ```bash
   docker compose up --build -d
   ```

4. **Acesse a aplicação**:
   - **Frontend (Agenda Pública & Painel)**: [http://localhost:5173](http://localhost:5173) (ou [http://localhost](http://localhost))
   - **Backend API REST**: [http://localhost:8080/api/v1](http://localhost:8080/api/v1)
   - **Healthcheck**: [http://localhost:8080/health](http://localhost:8080/health)

---

### Opção B — Execução Nativa (Desenvolvimento Local)

#### 1. Iniciar o Banco de Dados PostgreSQL
Certifique-se de que o PostgreSQL está em execução na porta `5432` com uma base de dados chamada `agenda_paroquial`.
Exemplo via container rápido:
```bash
docker run -d --name paroquia_db -p 5432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=agenda_paroquial postgres:16-alpine
```

#### 2. Executar o Backend GoLang
```bash
cd backend
go run ./cmd/server
```
*O backend aplica automaticamente as migrações SQL (`000001_init_schema` e `000002_seed_initial_data`) ao iniciar, populando a Matriz, as 2 comunidades, tipos de eventos e os usuários iniciais.*

#### 3. Executar o Frontend React
Em outro terminal:
```bash
cd frontend
npm install
npm run dev
```
Acesse [http://localhost:5173](http://localhost:5173).

---

## 4. Contas de Usuário Iniciais (Seed de Dados)

O sistema conta com um seletor no topo da tela para alternar entre os perfis e testar as permissões em tempo real:

| Nome | E-mail | Perfil | Responsabilidade |
|---|---|---|---|
| **Pe. Roberto Santos** | `padre.roberto@gmail.com` | **Administrador Geral** | Pároco (Acesso total, aprovações e gestão) |
| **Maria Helena da Silva** | `coordenacao.geral@gmail.com` | **Administrador Geral** | Coordenadora Geral da Paróquia |
| **Carlos Eduardo** | `carlos.pastoral@gmail.com` | **Coordenador** | Coordenador da Pastoral Familiar |
| **Ana Paula** | `anapaula.suplente@gmail.com` | **Suplente** | Suplente da Pastoral Familiar |
| **João Pedro** | `joao.participante@gmail.com` | **Usuário Comum** | Membro participante |

---

## 5. Como Executar os Testes Automatizados

No diretório `backend`:
```bash
cd backend
go test -v ./tests/...
```
Testes incluídos:
- `TestApprovalVsVisibilityRule`: Validação da independência entre aprovação e visibilidade pública.
- `TestSpaceReservationOverlap`: Detecção de sobreposição de horários e prevenção de conflitos de reservas.
- `TestJWTRBACClaims`: Validação de claims de segurança e papéis (Admin, Coordenador, etc.).
- `TestCalendarICSGeneration`: Validação do padrão RFC 5545 e alarmes de 2, 7 e 15 dias.
- `TestWaitlistExpiration`: Validação do prazo de expiração da fila de espera.

Para validação estática de tipos do Frontend:
```bash
cd frontend
npx tsc --noEmit
```

---

## 6. Funcionalidades Principais Implementadas

1. **Agenda Pública Interativa**:
   - Calendário mensal com navegação e cores por tipo de evento.
   - Alternância rápida para visualização em Lista/Cards.
   - Filtros dinâmicos por Comunidade, Pastoral e Tipo de Evento.
   - Modal com detalhes completos, fotos e botão **Como chegar** (Google Maps).
   - Botão **Adicionar ao meu Google Agenda** com dados pré-preenchidos.
   - Botão **Baixar .ics** formatado com lembretes automáticos para **2 dias, 7 dias e 15 dias antes**.

2. **Área Administrativa e Dashboard**:
   - Indicadores em tempo real: eventos futuros, aprovações pendentes, reservas pendentes, pastorais ativas, participantes e ocupação.
   - Fila de Aprovação com comparativo visual de alterações (preservação da versão aprovada anterior).

3. **Espaços e Reservas com Bloqueio de Conflitos**:
   - Reuniões são confirmadas automaticamente se o espaço estiver disponível.
   - Eventos especiais aguardam aprovação administrativa antes de confirmar o espaço.
   - Verificação transacional no PostgreSQL com bloqueio pessimista (`FOR UPDATE`).
   - Fila de espera automática quando houver conflito de horários.
   - Promoção e notificação automática do primeiro da fila ao cancelar uma reserva.

4. **Cadastro Único de Pessoas e LGPD**:
   - Busca prévia por nome para evitar duplicidades entre pastorais.
   - Histórico completo de participação (entradas e saídas).
   - Foto de perfil única opcional.
   - Relatórios estatísticos por faixa etária e por comunidade.

5. **Auditoria Centralizada e Imutável**:
   - Registro automático de todas as mutações com usuário, data/hora, IP, ação, entidade, valores anteriores e novos em formato JSONB.
   - Tabela imutável: sem endpoints ou permissões para alteração ou exclusão de logs.

6. **Divulgação nas Redes Sociais (Meta API)**:
   - Integração com contas oficiais de Instagram e Facebook por comunidade e paróquia.
   - Bloqueio de publicação para eventos que ainda não foram aprovados pela administração.
   - Registro do histórico de publicações com links e status.

