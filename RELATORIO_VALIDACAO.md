# Agenda Paroquial — versão de auditoria (não publicar)

## Alterações nesta revisão
- Migrations executadas em transação, com lock transacional e histórico privado; falhas não são ignoradas.
- Cliente HTTP trata respostas 204 sem tentar interpretar JSON.
- Workflow de validação para Go, Vite, auditoria npm e PostgreSQL 17 com checagem das 20 tabelas, RLS, privilégios e restrição de reservas.
- ZIP sem dependências instaladas, executáveis ou arquivos de ambiente privados.

## Resultados observados
- TypeScript: `tsc --noEmit`, código 0.
- Go: bloqueado por Go 1.23.2 local; go.mod requer 1.25.0; download indisponível por DNS/rede.
- Vite: bloqueado pela ausência do pacote nativo Rollup Linux no ZIP original.
- PostgreSQL: testes preparados, não executados; migrations ainda não aplicadas no Supabase.
- CI: preparado, não executado; código ainda não enviado ao GitHub.

## Bloqueios de produção
- Validar autorização granular de coordenadores e suplentes; operações estão temporariamente restritas a administradores.
- Implementar recuperação de senha, renovação de sessão, revogação efetiva e validar e-mails.
- Adaptar servidor Go ao runtime de hospedagem, uploads ao armazenamento persistente e testar isolamento de dados.
- Executar build, testes Go e SQL, auditoria de dependências e testes E2E antes de liberar.
- Não usar dados demonstrativos ou login de desenvolvimento em produção.
- Supabase dedicado criado: nrpivvqumwqwlgqvfzzc; custo de criação consultado: US$ 0/mês. Não há garantia de custo zero para uso acima dos limites.
