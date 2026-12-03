# Documentação das Regras de Negócio — Sistema de Gestão e Agenda Paroquial

Este documento detalha o conjunto completo de regras de negócio, fluxos de validação, matrizes de permissão e procedimentos implementados no sistema.

---

## 1. Controle de Acesso e Hierarquia de Perfis (RBAC)

### 1.1. Perfis Disponíveis
1. **Administrador Geral (`admin`)**:
   - Inicialmente ocupado pelo **Pároco** e pela **Coordenadora Geral da Paróquia**.
   - Acesso irrestrito a todos os módulos, configurações, relatórios, cadastros e aprovações.
   - Somente administradores gerais podem promover ou rebaixar outros usuários.
   - **Limite Configurável**: O número de administradores gerais ativos é controlado pelo parâmetro `max_admins` (padrão: 2). O sistema rejeita novas promoções caso o limite tenha sido atingido.

2. **Coordenador de Pastoral (`coordinator`)**:
   - Cada pastoral possui no máximo 1 coordenador ativo.
   - Permissões:
     - Cadastrar e editar eventos de sua responsabilidade ou da pastoral autorizada.
     - Solicitar reservas de espaços físicos.
     - Vincular e desvincular membros de sua pastoral.
     - Consultar participantes cadastrados.
   - Restrições:
     - Não pode criar ou alterar permissões de administradores.
     - Não pode aprovar eventos que exijam aprovação administrativa.
     - Não pode modificar dados cadastrais estruturais de outras pastorais sem autorização.

3. **Suplente de Pastoral (`substitute`)**:
   - Cada pastoral possui no máximo 1 suplente ativo.
   - Possui prerrogativas operacionais equivalentes às do coordenador dentro da pastoral para a qual foi designado.

4. **Usuário Comum (`common_user`)**:
   - Usuário autenticado que participa como membro, sem poderes de gerenciamento de pastorais ou aprovação.

---

## 2. Matriz de Aprovação de Eventos vs Visibilidade Pública

A visibilidade pública de um evento é **rigorosamente independente** do tipo de evento ou da exigência de aprovação.

### 2.1. Regra de Determinação de Aprovação
- O tipo de evento determina se há exigência de aprovação (`event_types.requires_approval`).
- O tipo **Reunião** é configurado de fábrica para **NÃO** exigir aprovação.
- Eventos de grande porte e comunitários (**Missa solene, Quermesse, Festa da Padroeira, Noite da Pizza, Noite do Pastel, Almoço Beneficente**) **EXIGEM** aprovação do Pároco ou Coordenador Geral.
- Somente Administradores Gerais podem modificar a flag `requires_approval` dos tipos de evento.

### 2.2. Tabela de Estados da Agenda Pública
| Tipo de Evento | Exige Aprovação? | Marcado como Público (`is_public`) | Situação do Evento | Exibição na Agenda Pública |
|---|---|---|---|---|
| **Reunião** | Não | Sim (`true`) | `approved` | **Exibido imediatamente** |
| **Reunião** | Não | Não (`false`) | `approved` | **Oculto** (Visível apenas internamente) |
| **Noite da Pizza** | Sim | Sim (`true`) | `pending_approval` | **Oculto** (Aguardando decisão administrativa) |
| **Noite da Pizza** | Sim | Sim (`true`) | `approved` | **Exibido para toda a comunidade** |
| **Festa Paroquial**| Sim | Não (`false`) | `approved` | **Oculto** (Evento interno restrito) |

---

## 3. Fluxo de Edição de Evento Aprovado e Preservação de Versão

Quando um evento com status `approved` sofre alterações em campos relevantes (título, comunidade, tipo, data/hora início ou término):
1. O backend serializa o estado atual do evento e o salva na coluna `previous_version_data` (JSONB).
2. O status do evento muda automaticamente para `pending_approval`.
3. **Comportamento na Agenda Pública**:
   - Enquanto as alterações estão sendo analisadas pelos administradores, a agenda pública continua exibindo os dados aprovados anteriormente (sem deixar a comunidade desinformada ou com dados inconsistentes).
4. **Parecer do Administrador**:
   - Se o administrador **aprovar** as alterações: `previous_version_data` é limpo e a nova versão entra em vigor na agenda pública.
   - Se o administrador **rejeitar**: o evento volta ao estado anterior ou permanece cancelado conforme o parecer.

---

## 4. Concorrência e Reservas de Espaços Físicos

### 4.1. Espaços Reserváveis vs Uso Litúrgico Exclusivo
- A Nave Principal da Igreja Matriz possui a flag `allows_reservation = false`. Ela não pode ser reservada livremente por coordenadores de pastoral, sendo de uso exclusivo paroquial.
- Salões, salas de catequese e cozinhas comunitárias possuem `allows_reservation = true`.

### 4.2. Conflito de Horários em Nível Transacional
Ao submeter uma reserva, o backend executa dentro de uma transação PostgreSQL com bloqueio pessimista:
```sql
SELECT COUNT(*) FROM space_reservations
WHERE space_id = $1 AND status = 'confirmed'
  AND (start_time < $3 AND end_time > $2)
FOR UPDATE;
```
- Se houver sobreposição:
  - O sistema impede a criação da reserva duplicada.
  - Se o espaço permitir fila (`allows_waitlist = true`), oferece imediatamente a opção de entrar na fila de espera.

### 4.3. Diferenciação por Tipo de Evento
- **Reunião**:
  - Como não exige aprovação paroquial, caso o espaço esteja livre, a reserva recebe o status `confirmed` **imediatamente**.
- **Evento Especial (Festa, Noite da Pizza, etc.)**:
  - A reserva recebe o status `pending_approval` e só é confirmada quando o evento for aprovado pelo administrador.

---

## 5. Fila de Espera de Espaços

1. Ao encontrar um espaço ocupado, o interessado pode se cadastrar na fila de espera.
2. Caso a reserva confirmada seja **cancelada**:
   - O primeiro interessado da fila tem seu status alterado para `notified`.
   - O campo `expires_at` é preenchido com a data atual acrescida do prazo configurado (`waitlist_confirmation_hours`, padrão: 24 horas).
   - O sistema **não confirma automaticamente**; o interessado deve acessar a tela "Fila de Espera" e clicar em "Confirmar Horário".
   - Se o interessado não confirmar até `expires_at`, seu registro expira e a oportunidade é transferida para o próximo da fila.

---

## 6. Cadastro Único de Pessoas e LGPD

1. **Unicidade**: O sistema mantém um registro centralizado de fiéis e participantes para evitar cadastros duplicados entre diferentes pastorais.
2. **Busca Prévia**: Antes de cadastrar um novo participante, o sistema realiza busca por nome e data de nascimento.
3. **Não Associação Automática**: Pessoas com o mesmo nome não são unificadas automaticamente sem confirmação explícita de usuário autorizado.
4. **Histórico de Participação**: O histórico registra a data de entrada (`joined_at`), papel desempenhado e data de saída (`left_at`), preservando a memória paroquial.
5. **Fotos**: O cadastro de pessoas comporta no máximo uma foto opcional de perfil.

---

## 7. Auditoria Centralizada e Imutável

1. **Escopo**: Todas as inclusões, alterações, exclusões, aprovações, promoções, reservas e publicações em redes sociais geram registros automáticos na tabela `audit_logs`.
2. **Imutabilidade**:
   - A API não possui métodos `PUT`, `PATCH` ou `DELETE` para a tabela de auditoria.
   - Nem mesmo administradores podem alterar ou remover registros pela interface.
3. **Segurança**:
   - Senhas, tokens e credenciais confidenciais nunca são gravados nos campos `old_values` ou `new_values`.

---

## 8. Integrações Oficiais

### 8.1. Google Agenda
- **Link Direto**: Gera link template do Google Calendar preenchido com título, datas em UTC, descrição e localização.
- **Exportação .ics (RFC 5545)**: Gera arquivo com alarmes de lembrete configurados para:
  - 15 dias antes (`TRIGGER:-P15D`)
  - 7 dias antes (`TRIGGER:-P7D`)
  - 2 dias antes (`TRIGGER:-P2D`)

### 8.2. Meta Graph API (Instagram e Facebook)
- Cada comunidade e a paróquia podem ter suas próprias contas cadastradas.
- Eventos que exigem aprovação **só podem ser postados após aprovação**.
- As tentativas de publicação são registradas com data, usuário, status (`published` ou `failed`) e link da postagem resultante.

