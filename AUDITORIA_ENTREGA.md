# Auditoria de entrega — Agenda Paroquial

**Data:** 16/12/2026  
**Escopo:** preparação do frontend para entrega ao responsável pelo backend.  
**Estado desta entrega:** frontend React/Vite preparado para deploy estático; integração de produção depende da API Go e de sua configuração.

## 1. O que foi feito nesta etapa

- Preparada a publicação do frontend separado do backend, com diretório raiz `frontend`, build Vite e saída `dist`.
- Adicionado fallback SPA em `frontend/vercel.json`, para que rotas do React Router possam ser abertas diretamente e atualizadas.
- Adicionada configuração opcional `VITE_API_BASE_URL`, que aponta para a origem pública da API Go sem repetir `/api/v1`.
- Melhorada a navegação responsiva, com menu para dispositivos móveis e acesso mais claro ao painel.
- Removidos dados de contato, endereços e redes sociais fictícios do rodapé. Agora a interface não apresenta esses dados como se fossem oficiais.
- Melhorados estados de carregamento, erro, tentativa novamente e lista vazia das páginas de comunidades e pastorais.
- Removido nome de paróquia de exemplo como fallback na página pública da agenda.
- Corrigido o estado de autenticação do frontend para não apagar tokens ao iniciar o app. A sessão ainda fica somente em memória e será perdida ao recarregar a página; isso está listado como pendência de integração.
- Criada documentação de auditoria, passagem técnica e publicação.
- Tornado inofensivo o script de rollback do seed de demonstração, que antes executava exclusões amplas em tabelas do banco.

## 2. O que não foi feito (intencionalmente)

- Nenhum banco foi criado, conectado, limpo, apagado ou migrado por esta entrega.
- Nenhum registro real ou de demonstração foi inserido em banco remoto.
- Nenhuma senha, chave, token ou credencial foi gerada.
- Nenhum provedor de autenticação, armazenamento de imagens ou serviço pago foi contratado.
- O backend Go não foi reescrito nem declarado pronto.
- Não foram criados dados fictícios para fazer a agenda parecer preenchida.

O script `backend/demo/000002_seed_initial_data.up.sql` contém dados ilustrativos (nomes, e-mails, endereços e comunidades de exemplo). **Não executar esse arquivo em produção.** A interface agora apresenta estados vazios quando a API retorna listas sem registros.

## 3. Estado funcional por camada

| Camada | Estado | Observação |
|---|---|---|
| Frontend React + TypeScript | Preparado | Rotas, componentes e telas existentes; build precisa continuar validado no CI. |
| Interface pública | Preparada | Agenda, comunidades e pastorais consultam a API; sem API, não há conteúdo dinâmico. |
| Painel administrativo | Parcial / dependente da API | Telas existem, mas login, permissões e operações reais dependem do backend. |
| Cliente HTTP | Preparado para integração | Usa `VITE_API_BASE_URL` e acrescenta `/api/v1`. |
| Backend Go | Existe no repositório | Deve ser revisado e assumido pelo parceiro antes de uso real. |
| PostgreSQL / Supabase | Não conectado nesta entrega | Nenhum banco foi criado nem apagado. |
| Deploy Vercel | Configuração frontend documentada | Publica somente o frontend; não garante API disponível. |

## 4. Pontos críticos encontrados para o parceiro

1. **Persistência de sessão:** `AuthContext` mantém token apenas em memória. Implementar sessão segura e renovação/validação ao recarregar, sem colocar segredos em `localStorage` por conveniência. Preferir cookie HttpOnly, Secure, SameSite quando a arquitetura permitir; caso use bearer token, documentar armazenamento, expiração, refresh e proteção contra XSS.
2. **Contrato de autenticação:** confirmar se o endpoint `POST /api/v1/auth/login` está alinhado ao método Supabase Auth utilizado pelo backend e ao formato de resposta `{ token, user }` esperado pelo frontend. A configuração de Supabase no backend é obrigatória fora do login de desenvolvimento.
3. **Autorização/RBAC:** revisar matriz de papéis. O frontend apresenta permissões de administrador/coordenador/suplente, mas o roteador atual protege a maior parte das operações administrativas com `RequireAdmin`. O parceiro deve definir e aplicar regras por recurso, comunidade e pastoral no servidor; esconder links no frontend não é segurança.
4. **Eventos:** validar campos obrigatórios, datas com fuso `America/Sao_Paulo`, aprovação, visibilidade pública e histórico de versões. Conferir payloads e nomes dos campos contra DTOs reais.
5. **Reservas e fila:** validar conflitos sob transação no banco, concorrência, cancelamento, expiração e promoção de fila. Não confiar em validação apenas no navegador.
6. **Recuperação de senha:** validar fluxo completo de emissão, expiração, uso único e redirecionamento do link de recuperação. Não registrar tokens nos logs.
7. **CORS e domínios:** configurar `APP_URL` no backend para a origem exata do frontend Vercel; testar também previews se forem utilizados. Permitir `Authorization` e `Content-Type` e os métodos necessários.
8. **Imagens e uploads:** armazenamento persistente e regras de leitura ainda precisam ser definidos. Não usar disco efêmero de Function para arquivos permanentes.
9. **Redes sociais:** tokens Meta e permissões devem ficar somente no servidor. Não expor segredos em variáveis `VITE_*`.
10. **Dados e LGPD:** definir retenção, base legal, consentimentos quando aplicável, acesso, exportação e exclusão de dados pessoais, trilhas de auditoria e política de backup.
11. **Configuração do banco:** o projeto contém migrações estruturais em `backend/migrations`, migrações de privilégios em `supabase/migrations` e seed demonstrativo separado em `backend/demo`. Auditar a ordem e o ambiente de execução antes de aplicar qualquer migration. Fazer backup e aprovação explícita antes de qualquer operação destrutiva.

## 5. Critérios de aceite antes de chamar de produção

- [ ] API Go implantada em ambiente controlado e healthcheck respondendo.
- [ ] Banco criado/configurado pelo responsável, migrations revisadas e aplicadas com backup.
- [ ] Seed demonstrativo não executado em produção.
- [ ] Login, logout, recuperação e renovação de sessão testados.
- [ ] Matriz RBAC validada com contas de teste reais e sem usuários fictícios.
- [ ] Agenda pública carrega dados reais; filtros, calendário e detalhe funcionam.
- [ ] CRUD de eventos, aprovação, reservas, fila, pessoas e pastorais testados.
- [ ] CORS, HTTPS, cookies/tokens, CSP, headers e logs revisados.
- [ ] Uploads e imagens persistem após reinício/deploy.
- [ ] Testes mobile, teclado, leitor de tela, estados vazios e erros concluídos.
- [ ] Backup/restore testado e procedimento de incidentes definido.
- [ ] Deploy Vercel de produção confirmado após integração da API.

## 6. Resultado

Esta entrega deixa o frontend organizado para o parceiro integrar e documenta os riscos. **Não significa que o sistema completo esteja operacional**: sem backend configurado e banco preparado, operações dinâmicas e administrativas não podem ser consideradas funcionais.
