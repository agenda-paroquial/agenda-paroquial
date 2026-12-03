# Arquitetura e Modelo Relacional — Sistema de Gestão e Agenda Paroquial

Este documento apresenta a arquitetura detalhada e o modelo de dados relacional para o Sistema de Gestão e Agenda Paroquial.

---

## 1. Visão Geral da Arquitetura

O sistema é construído sobre uma arquitetura modular em camadas, desacoplando completamente a interface pública e administrativa, o backend de regras de negócio, a persistência relacional e as integrações externas (Google Calendar e Meta APIs).

```
                      +---------------------------------------+
                      |             Clientes Web              |
                      |   - Agenda Pública (Visitantes)      |
                      |   - Painel Administrativo (Coord/ADM) |
                      +-------------------+-------------------+
                                          |
                                HTTP/JSON (REST)
                                          v
                      +---------------------------------------+
                      |            Backend GoLang             |
                      |                                       |
                      | [Middleware Layer]                    |
                      |   - CORS, Request Logger, Recovery    |
                      |   - Auth (Google OIDC / JWT Session)  |
                      |   - RBAC & Parish/Pastoral Scopes     |
                      |                                       |
                      | [Handler Layer]                       |
                      |   - Parish, Community, People, Event  |
                      |   - Reservation, Approval, Social     |
                      |                                       |
                      | [Service & Business Logic Layer]      |
                      |   - Approval Workflow & Versioning    |
                      |   - Space Concurrency & Lock Engine   |
                      |   - Waitlist Promotion Dispatcher     |
                      |   - Recurrence Expander               |
                      |   - Centralized Tamper-proof Audit    |
                      |                                       |
                      | [Repository Layer]                    |
                      |   - PostgreSQL Driver (pgx/sql)       |
                      |   - ACID Transactions & Row Locking   |
                      +---------+-------------------+---------+
                                |                   |
                 +--------------+                   +--------------+
                 v                                                 v
  +-----------------------------+                   +-----------------------------+
  |    PostgreSQL Database      |                   |    External Integrations    |
  |  - Schemas, Tables, Indexes |                   |  - Google OAuth / Calendar  |
  |  - Foreign Keys, Triggers   |                   |  - Meta Graph API (IG / FB) |
  |  - Immutable Audit Table    |                   |  - Local / Object Storage   |
  +-----------------------------+                   +-----------------------------+
```

---

## 2. Tecnologias e Bibliotecas Escolhidas

### Backend (GoLang)
- **Linguagem**: Go 1.22+
- **Roteador HTTP / Framework Web**: `gin-gonic/gin` (alta performance, robustez, middlewares, fácil integração com OpenAPI)
- **Acesso ao Banco de Dados**: `database/sql` com driver `jackc/pgx/v5` e queries tipadas e transacionais para garantir isolamento e concorrência estrita em reservas.
- **Autenticação**: Google OAuth2 / OpenID Connect token validator (`google.golang.org/api/idtoken`) com emissão de JWT seguro assinado (HMAC-SHA256) e suporte a credenciais de teste para desenvolvimento offline.
- **Auditoria**: Interceptor de auditoria transacional que registra `old_values` e `new_values` em formato JSONB.
- **Documentação de API**: Swagger / OpenAPI 3.0 via `swaggo/swag`.
- **Manipulação de Arquivos e Imagens**: Validador de MIME type (`net/http.DetectContentType`), limite de tamanho configurável (10MB), geração de nomes seguros (UUID v4) e persistência em diretório dedicado (`/uploads`).
- **Geração de iCalendar (.ics)**: Biblioteca nativa Go formatada em RFC 5545 com suporte a alarmes de 2, 7 e 15 dias (`VALARM`).

### Frontend (React + TypeScript)
- **Framework**: React 18+ com TypeScript
- **Bundler & Dev Server**: Vite
- **Estilização**: Tailwind CSS com paleta litúrgica sóbria e acolhedora (Navy Blue, Gold/Amber, Slate).
- **Ícones**: `lucide-react`
- **Roteamento**: `react-router-dom`
- **Gerenciamento de Estado / Requisições**: Context API (AuthContext, ToastContext) + Fetch tipado.
- **Calendário Interativo**: Grid mensal personalizado e responsivo com navegação rápida, tags por tipo de evento e filtros integrados.

### Banco de Dados (PostgreSQL)
- **Versão**: PostgreSQL 16+
- **Fuso Horário Padrão**: `America/Sao_Paulo` (armazenamento estrito em `TIMESTAMPTZ`).
- **Mecanismos de Integridade**: Chaves estrangeiras com `ON DELETE RESTRICT` em dados sensíveis, índices B-Tree e índices parciais, constraints de unicidade e transações com bloqueio pessimista (`SELECT ... FOR UPDATE`) no agendamento de espaços.

---

## 3. Modelo Relacional do Banco de Dados (PostgreSQL)

### Diagrama Entidade-Relacionamento Resumido

```mermaid
erDiagram
    PARISHES ||--o{ COMMUNITIES : "possui"
    COMMUNITIES ||--o{ SPACES : "possui"
    COMMUNITIES ||--o{ PASTORAL_COMMUNITIES : "associa"
    PASTORALS ||--o{ PASTORAL_COMMUNITIES : "atua em"
    PEOPLE ||--o{ PASTORAL_MEMBERS : "participa"
    PASTORALS ||--o{ PASTORAL_MEMBERS : "composta por"
    PEOPLE ||--o| USERS : "associa conta"
    COMMUNITIES ||--o{ EVENTS : "sedia"
    PASTORALS ||--o{ EVENTS : "organiza"
    EVENT_TYPES ||--o{ EVENTS : "classifica"
    EVENTS ||--o{ EVENT_COLLABORATORS : "colaboram"
    PASTORALS ||--o{ EVENT_COLLABORATORS : "participa"
    EVENTS ||--o{ EVENT_APPROVALS : "avalia"
    SPACES ||--o{ SPACE_RESERVATIONS : "reserva"
    EVENTS ||--o| SPACE_RESERVATIONS : "vincula"
    SPACES ||--o{ SPACE_WAITLIST : "espera"
    EVENTS ||--o{ SOCIAL_PUBLICATIONS : "divulga"
    USERS ||--o{ AUDIT_LOGS : "executa"
```

---

## 4. Estrutura das Tabelas Principais

1. `parishes`: Identificador, nome, pároco, endereço, cidade, estado, CEP, contatos, redes sociais, geolocalização e foto.
2. `communities`: Igrejas e comunidades vinculadas à paróquia, com padroeiro, contatos, redes sociais individuais e mapas.
3. `people`: Cadastro único de pessoas (LGPD), sem duplicidade, histórico de participação e foto de perfil opcional única.
4. `users`: Contas de acesso autenticadas por Google OAuth / Email, com papéis (`admin`, `coordinator`, `substitute`, `common_user`), vinculadas opcionalmente ao registro de pessoa.
5. `pastorals`: Nome, descrição, vínculo de no máximo 1 coordenador e 1 suplente, status e fotos.
6. `pastoral_communities`: Vínculo N:N permitindo que uma pastoral atue em múltiplas comunidades.
7. `pastoral_members`: Histórico de participação de pessoas nas pastorais, datas de entrada e saída.
8. `event_types`: Cadastro de tipos com flag crítica `requires_approval`. Ex: "Reunião" = false; "Quermesse", "Festa", "Noite da Pizza" = true.
9. `spaces`: Espaços físicos vinculados a comunidades, capacidade, fotos, flags `allows_reservation` e `allows_waitlist`.
10. `events`: Eventos da paróquia com data/hora, tipo, comunidade, pastoral organizadora, status de aprovação (`draft`, `pending_approval`, `approved`, etc.), flag independente `is_public`, poster, galeria e snapshot de versão anterior (`previous_version_data`).
11. `event_collaborating_pastorals`: Pastorais colaboradoras do evento.
12. `event_approvals`: Histórico de despachos de aprovação/rejeição/correção emitidos por administradores.
13. `event_recurrences`: Definições de recorrência (diária, semanal, mensal, anual, datas personalizadas).
14. `space_reservations`: Reservas de espaços físicos, checagem estrita de conflitos em transação PostgreSQL.
15. `space_waitlist`: Fila de espera com notificação e tempo limite configurável.
16. `images`: Galeria polimórfica para paróquia, comunidades, pastorais, eventos e espaços físicos.
17. `social_accounts`: Contas de Instagram e Facebook por comunidade e paróquia.
18. `social_publications`: Histórico de postagens nas redes sociais via Meta Graph API.
19. `system_settings`: Configurações globais (limite de administradores, tolerância da fila de espera, tema da paróquia).
20. `audit_logs`: Tabela centralizada, somente-leitura (sem endpoints de alteração ou exclusão), com dados anteriores e novos em JSONB.

---

## 5. Regras de Negócio Críticas e Máquinas de Estado

### 5.1. Matriz de Aprovação vs Visibilidade Pública
| Tipo de Evento | Exige Aprovação? | Marcado como Público? | Visível na Agenda Pública? | Reserva de Espaço |
|---|---|---|---|---|
| **Reunião de Pastoral** | Não | Sim | **Sim imediatamente** | Confirmada automaticamente (se livre) |
| **Reunião de Pastoral** | Não | Não (Interno) | Não (Somente membros) | Confirmada automaticamente (se livre) |
| **Noite da Pizza / Festa** | Sim | Sim | **Apenas após aprovação** | Aguarda aprovação do evento |
| **Festa Paroquial** | Sim | Não (Interno) | Não (Mesmo aprovada) | Aguarda aprovação do evento |

### 5.2. Edição de Evento Aprovado
Quando um evento já `approved` tiver campos relevantes alterados (data, horário, local, pastoral, tipo):
1. O estado atual é serializado e salvo em `previous_version_data`.
2. O evento entra em `pending_approval`.
3. Na agenda pública, a versão anterior aprovada continua sendo exibida até que o administrador aprove as novas alterações.
4. Ao ser aprovado, `previous_version_data` é limpo e a nova versão entra no ar.

### 5.3. Prevenção de Conflitos e Fila de Espera
1. Qualquer reserva inicia uma transação com `SELECT ... FROM space_reservations WHERE space_id = $1 AND status = 'confirmed' AND (start_time < $3 AND end_time > $2) FOR UPDATE`.
2. Se houver sobreposição:
   - O sistema rejeita o conflito.
   - Se o espaço permitir fila de espera (`allows_waitlist = true`), oferece a opção de cadastro na fila.
3. Se uma reserva confirmada for cancelada:
   - O primeiro interessado na fila de espera recebe o status `notified` com expiração de X horas (padrão: 24h).
   - O usuário pode confirmar ou recusar.
   - Se expirar, passa automaticamente para o próximo da fila.

