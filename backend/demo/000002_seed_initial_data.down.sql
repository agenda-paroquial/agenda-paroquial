-- Rollback demonstrativo desabilitado por segurança.
-- A versão anterior executava DELETE em tabelas de negócio inteiras e poderia
-- remover dados que não pertencem ao conjunto de demonstração.
-- Não existe rollback automático deste seed. Faça limpeza seletiva e aprovada
-- em banco descartável, com backup, se houver necessidade de teste.
SELECT 'Rollback de dados demonstrativos desabilitado; nenhuma linha foi removida.' AS notice;
