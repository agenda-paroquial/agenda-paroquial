-- ==============================================================================
-- Migration 000002: Seed Initial Data
-- Dados Iniciais da Paróquia, Comunidades, Pessoas, Tipos de Eventos, Espaços e Usuários
-- ==============================================================================

-- 1. PARÓQUIA PRINCIPAL
INSERT INTO parishes (
    id, name, pastor_name, address, city, state, zip_code, phone, email,
    description, website, instagram, facebook, latitude, longitude,
    google_maps_url, main_photo_url, is_active
) VALUES (
    'a1b2c3d4-0001-4000-8000-000000000001',
    'Paróquia São José Operário',
    'Pe. Roberto Santos',
    'Praça da Matriz, 100 - Centro',
    'São Paulo',
    'SP',
    '01000-000',
    '(11) 3322-1100',
    'contato@paroquiasaojose.org.br',
    'Paróquia católica fundada em 1954, acolhendo a comunidade com fé, caridade e fraternidade.',
    'https://paroquiasaojose.org.br',
    'https://instagram.com/paroquia.saojose',
    'https://facebook.com/paroquia.saojose',
    -23.550520,
    -46.633308,
    'https://maps.google.com/?q=-23.550520,-46.633308',
    'https://images.unsplash.com/photo-1548625361-195fe57876a4?auto=format&fit=crop&w=1200&q=80',
    TRUE
) ON CONFLICT (id) DO NOTHING;

-- 2. DUAS COMUNIDADES VINCULADAS
INSERT INTO communities (
    id, parish_id, name, patron_saint, address, phone, email,
    description, instagram, facebook, latitude, longitude,
    google_maps_url, main_photo_url, status
) VALUES 
(
    'b2c3d4e5-0002-4000-8000-000000000001',
    'a1b2c3d4-0001-4000-8000-000000000001',
    'Igreja Matriz São José',
    'São José Operário',
    'Praça da Matriz, 100 - Centro',
    '(11) 3322-1100',
    'matriz@paroquiasaojose.org.br',
    'Igreja Matriz e sede paroquial, centro litúrgico e pastoral da paróquia.',
    'https://instagram.com/matriz.saojose',
    'https://facebook.com/matriz.saojose',
    -23.550520,
    -46.633308,
    'https://maps.google.com/?q=-23.550520,-46.633308',
    'https://images.unsplash.com/photo-1548625361-195fe57876a4?auto=format&fit=crop&w=1200&q=80',
    'active'
),
(
    'b2c3d4e5-0002-4000-8000-000000000002',
    'a1b2c3d4-0001-4000-8000-000000000001',
    'Comunidade Nossa Senhora das Graças',
    'Nossa Senhora das Graças',
    'Rua das Palmeiras, 350 - Jardim Esperança',
    '(11) 3322-1102',
    'nsgracas@paroquiasaojose.org.br',
    'Comunidade vibrante com forte atuação social e catequética.',
    'https://instagram.com/comunidade.nsgracas',
    'https://facebook.com/comunidade.nsgracas',
    -23.558500,
    -46.645000,
    'https://maps.google.com/?q=-23.558500,-46.645000',
    'https://images.unsplash.com/photo-1519817650390-64a93db51149?auto=format&fit=crop&w=1200&q=80',
    'active'
),
(
    'b2c3d4e5-0002-4000-8000-000000000003',
    'a1b2c3d4-0001-4000-8000-000000000001',
    'Comunidade São Francisco de Assis',
    'São Francisco de Assis',
    'Av. dos Girassóis, 780 - Vila Nova',
    '(11) 3322-1103',
    'saofrancisco@paroquiasaojose.org.br',
    'Comunidade acolhedora com dedicação à caridade e preservação da criação.',
    'https://instagram.com/comunidade.sfrancisco',
    'https://facebook.com/comunidade.sfrancisco',
    -23.565000,
    -46.620000,
    'https://maps.google.com/?q=-23.565000,-46.620000',
    'https://images.unsplash.com/photo-1438032005730-c779502df39b?auto=format&fit=crop&w=1200&q=80',
    'active'
) ON CONFLICT (id) DO NOTHING;

-- 3. CADASTRO DE PESSOAS INICIAIS
INSERT INTO people (id, full_name, birth_date, gender, profile_photo_url, status) VALUES
(
    'c3d4e5f6-0003-4000-8000-000000000001',
    'Pe. Roberto Santos',
    '1972-04-15',
    'Masculino',
    'https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?auto=format&fit=crop&w=300&q=80',
    'active'
),
(
    'c3d4e5f6-0003-4000-8000-000000000002',
    'Maria Helena da Silva',
    '1980-08-22',
    'Feminino',
    'https://images.unsplash.com/photo-1544005313-94ddf0286df2?auto=format&fit=crop&w=300&q=80',
    'active'
),
(
    'c3d4e5f6-0003-4000-8000-000000000003',
    'Carlos Eduardo de Oliveira',
    '1985-11-10',
    'Masculino',
    'https://images.unsplash.com/photo-1500648767791-00dcc994a43e?auto=format&fit=crop&w=300&q=80',
    'active'
),
(
    'c3d4e5f6-0003-4000-8000-000000000004',
    'Ana Paula Guimarães',
    '1988-03-30',
    'Feminino',
    'https://images.unsplash.com/photo-1573496359142-b8d87734a5a2?auto=format&fit=crop&w=300&q=80',
    'active'
),
(
    'c3d4e5f6-0003-4000-8000-000000000005',
    'João Pedro Alencar',
    '1995-06-18',
    'Masculino',
    NULL,
    'active'
) ON CONFLICT (id) DO NOTHING;

-- 4. USUÁRIOS E CONTROLE DE ACESSO INICIAIS
-- Administradores iniciais: Pároco e Coordenadora Geral (limite inicial = 2)
INSERT INTO users (id, email, name, person_id, role, status) VALUES
(
    'd4e5f6a7-0004-4000-8000-000000000001',
    'padre.roberto@gmail.com',
    'Pe. Roberto Santos',
    'c3d4e5f6-0003-4000-8000-000000000001',
    'admin',
    'active'
),
(
    'd4e5f6a7-0004-4000-8000-000000000002',
    'coordenacao.geral@gmail.com',
    'Maria Helena da Silva',
    'c3d4e5f6-0003-4000-8000-000000000002',
    'admin',
    'active'
),
(
    'd4e5f6a7-0004-4000-8000-000000000003',
    'carlos.pastoral@gmail.com',
    'Carlos Eduardo de Oliveira',
    'c3d4e5f6-0003-4000-8000-000000000003',
    'coordinator',
    'active'
),
(
    'd4e5f6a7-0004-4000-8000-000000000004',
    'anapaula.suplente@gmail.com',
    'Ana Paula Guimarães',
    'c3d4e5f6-0003-4000-8000-000000000004',
    'substitute',
    'active'
),
(
    'd4e5f6a7-0004-4000-8000-000000000005',
    'joao.participante@gmail.com',
    'João Pedro Alencar',
    'c3d4e5f6-0003-4000-8000-000000000005',
    'common_user',
    'active'
) ON CONFLICT (email) DO NOTHING;

-- 5. PASTORAIS
INSERT INTO pastorals (id, name, description, coordinator_person_id, substitute_person_id, main_photo_url, status) VALUES
(
    'e5f6a7b8-0005-4000-8000-000000000001',
    'Pastoral Familiar',
    'Acompanhamento e fortalecimento dos laços familiares e evangelização no matrimônio.',
    'c3d4e5f6-0003-4000-8000-000000000003',
    'c3d4e5f6-0003-4000-8000-000000000004',
    'https://images.unsplash.com/photo-1511895426328-dc8714191300?auto=format&fit=crop&w=800&q=80',
    'active'
),
(
    'e5f6a7b8-0005-4000-8000-000000000002',
    'Pastoral da Juventude',
    'Encontros, dinâmicas, espiritualidade e protagonismo jovem na Igreja.',
    NULL,
    NULL,
    'https://images.unsplash.com/photo-1529156069898-49953e39b3ac?auto=format&fit=crop&w=800&q=80',
    'active'
),
(
    'e5f6a7b8-0005-4000-8000-000000000003',
    'Pastoral Litúrgica e Canto',
    'Preparação das celebrações litúrgicas, leituras, coroinhas e ministério de música.',
    NULL,
    NULL,
    'https://images.unsplash.com/photo-1510915361894-db8b60106cb1?auto=format&fit=crop&w=800&q=80',
    'active'
) ON CONFLICT (id) DO NOTHING;

-- Pastoral vinculada a múltiplas comunidades
INSERT INTO pastoral_communities (pastoral_id, community_id) VALUES
('e5f6a7b8-0005-4000-8000-000000000001', 'b2c3d4e5-0002-4000-8000-000000000001'),
('e5f6a7b8-0005-4000-8000-000000000001', 'b2c3d4e5-0002-4000-8000-000000000002'),
('e5f6a7b8-0005-4000-8000-000000000002', 'b2c3d4e5-0002-4000-8000-000000000001'),
('e5f6a7b8-0005-4000-8000-000000000003', 'b2c3d4e5-0002-4000-8000-000000000001'),
('e5f6a7b8-0005-4000-8000-000000000003', 'b2c3d4e5-0002-4000-8000-000000000003')
ON CONFLICT DO NOTHING;

-- Membros das pastorais com histórico
INSERT INTO pastoral_members (pastoral_id, person_id, role, joined_at, status) VALUES
('e5f6a7b8-0005-4000-8000-000000000001', 'c3d4e5f6-0003-4000-8000-000000000003', 'coordinator', '2024-01-10 10:00:00-03', 'active'),
('e5f6a7b8-0005-4000-8000-000000000001', 'c3d4e5f6-0003-4000-8000-000000000004', 'substitute', '2024-01-10 10:00:00-03', 'active'),
('e5f6a7b8-0005-4000-8000-000000000001', 'c3d4e5f6-0003-4000-8000-000000000005', 'member', '2024-03-01 14:00:00-03', 'active')
ON CONFLICT DO NOTHING;

-- 6. TIPOS DE EVENTOS (Regra: Reunião NÃO exige aprovação, festas/almoços/quermesses EXIGEM)
INSERT INTO event_types (id, name, description, requires_approval, status) VALUES
('f6a7b8c9-0006-4000-8000-000000000001', 'Reunião', 'Reuniões ordinárias e extraordinárias de pastorais', FALSE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000002', 'Missa', 'Santas Missas e celebrações eucarísticas', FALSE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000003', 'Celebração', 'Celebrações da Palavra e ritos litúrgicos', FALSE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000004', 'Novena', 'Novenas e tríduos preparatórios', TRUE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000005', 'Quermesse', 'Festa popular com barracas e confraternização', TRUE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000006', 'Festa', 'Festa do padroeiro ou festividades especiais', TRUE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000007', 'Noite da Pizza', 'Evento gastronômico beneficente da paróquia', TRUE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000008', 'Noite do Pastel', 'Evento beneficente de confraternização', TRUE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000009', 'Almoço beneficente', 'Almoços comunitários para arrecadação', TRUE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000010', 'Formação', 'Cursos e retiros de formação espiritual e litúrgica', FALSE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000011', 'Catequese', 'Encontros de catequese da iniciação cristã', FALSE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000012', 'Evento administrativo', 'Reuniões do conselho paroquial e prestação de contas', TRUE, 'active'),
('f6a7b8c9-0006-4000-8000-000000000013', 'Outros', 'Outros tipos de eventos e encontros comunitários', TRUE, 'active')
ON CONFLICT (id) DO NOTHING;

-- 7. ESPAÇOS FÍSICOS
-- Observação da Regra: "A igreja poderá ser cadastrada como espaço de uso exclusivo da paróquia.
-- Nesse caso, o campo Permite reserva? ficará desmarcado."
INSERT INTO spaces (id, community_id, name, description, capacity, allows_reservation, allows_waitlist, status) VALUES
(
    '07a8b9c0-0007-4000-8000-000000000001',
    'b2c3d4e5-0002-4000-8000-000000000001',
    'Salão Paroquial São José',
    'Salão amplo com mesas, cadeiras, palco e sistema de som para grandes eventos.',
    250,
    TRUE,
    TRUE,
    'active'
),
(
    '07a8b9c0-0007-4000-8000-000000000002',
    'b2c3d4e5-0002-4000-8000-000000000001',
    'Nave da Igreja Matriz (Uso Litúrgico Exclusivo)',
    'Espaço sagrado principal destinado a celebrações, missas e sacramentos.',
    500,
    FALSE, -- Não permite reserva livre por coordenadores!
    FALSE,
    'active'
),
(
    '07a8b9c0-0007-4000-8000-000000000003',
    'b2c3d4e5-0002-4000-8000-000000000001',
    'Sala 01 de Catequese e Reuniões',
    'Sala equipada com cadeiras universitárias, lousa e projetor.',
    35,
    TRUE,
    TRUE,
    'active'
),
(
    '07a8b9c0-0007-4000-8000-000000000004',
    'b2c3d4e5-0002-4000-8000-000000000001',
    'Cozinha Industrial Comunitária',
    'Cozinha completa com fornos industriais, freezers e bancadas inox para eventos gastronômicos.',
    15,
    TRUE,
    TRUE,
    'active'
),
(
    '07a8b9c0-0007-4000-8000-000000000005',
    'b2c3d4e5-0002-4000-8000-000000000002',
    'Salão Comunitário N. Sra. das Graças',
    'Salão comunitário com churrasqueira e pátio anexo.',
    120,
    TRUE,
    TRUE,
    'active'
) ON CONFLICT (id) DO NOTHING;

-- 8. CONFIGURAÇÕES GLOBAIS
INSERT INTO system_settings (key, value, description) VALUES
(
    'max_admins',
    '2',
    'Limite máximo configurável de Administradores Gerais da paróquia.'
),
(
    'waitlist_confirmation_hours',
    '24',
    'Prazo em horas para o interessado na fila de espera confirmar o interesse após notificação.'
),
(
    'parish_identity',
    '{"name": "Paróquia São José Operário", "diocese": "Arquidiocese de São Paulo", "primary_color": "#1e3a8a", "secondary_color": "#d97706", "logo_url": ""}',
    'Informações de identidade visual e personalização da paróquia.'
) ON CONFLICT (key) DO NOTHING;

-- 9. EVENTOS DE EXEMPLO REALISTAS
-- Evento 1: Reunião Ordinária da Pastoral Familiar (Reunião -> Não exige aprovação -> Pública e Aprovada imediatamente)
INSERT INTO events (
    id, title, description, event_type_id, community_id, organizing_pastoral_id,
    start_date, end_date, address, location_details,
    created_by_user_id, status, is_public
) VALUES (
    '18a9b0c1-0008-4000-8000-000000000001',
    'Reunião Mensal da Pastoral Familiar',
    'Planejamento dos encontros de noivos e acolhida de novas famílias da comunidade.',
    'f6a7b8c9-0006-4000-8000-000000000001', -- Reunião
    'b2c3d4e5-0002-4000-8000-000000000001',
    'e5f6a7b8-0005-4000-8000-000000000001',
    CURRENT_TIMESTAMP + INTERVAL '3 days' + INTERVAL '19 hours',
    CURRENT_TIMESTAMP + INTERVAL '3 days' + INTERVAL '21 hours',
    'Praça da Matriz, 100 - Centro',
    'Sala 01 de Catequese e Reuniões',
    'd4e5f6a7-0004-4000-8000-000000000003', -- Carlos Eduardo
    'approved',
    TRUE
) ON CONFLICT (id) DO NOTHING;

-- Reserva automática vinculada à reunião (confirmada de imediato)
INSERT INTO space_reservations (
    id, space_id, start_time, end_time, requested_by_user_id,
    pastoral_id, purpose, event_id, status
) VALUES (
    '29b0c1d2-0009-4000-8000-000000000001',
    '07a8b9c0-0007-4000-8000-000000000003', -- Sala 01
    CURRENT_TIMESTAMP + INTERVAL '3 days' + INTERVAL '19 hours',
    CURRENT_TIMESTAMP + INTERVAL '3 days' + INTERVAL '21 hours',
    'd4e5f6a7-0004-4000-8000-000000000003',
    'e5f6a7b8-0005-4000-8000-000000000001',
    'Reunião Mensal da Pastoral Familiar',
    '18a9b0c1-0008-4000-8000-000000000001',
    'confirmed'
) ON CONFLICT (id) DO NOTHING;

-- Evento 2: Noite da Pizza Paroquial 2026 (Exige aprovação -> Já aprovada -> Pública e com cartaz)
INSERT INTO events (
    id, title, description, event_type_id, community_id, organizing_pastoral_id,
    start_date, end_date, address, location_details,
    main_poster_url, created_by_user_id, status, is_public
) VALUES (
    '18a9b0c1-0008-4000-8000-000000000002',
    'Grande Noite da Pizza Paroquial',
    'Venha partilhar uma noite especial com deliciosas pizzas artesanais em prol das obras sociais da paróquia! Convites à venda na secretaria.',
    'f6a7b8c9-0006-4000-8000-000000000007', -- Noite da Pizza
    'b2c3d4e5-0002-4000-8000-000000000001',
    'e5f6a7b8-0005-4000-8000-000000000001',
    CURRENT_TIMESTAMP + INTERVAL '10 days' + INTERVAL '20 hours',
    CURRENT_TIMESTAMP + INTERVAL '10 days' + INTERVAL '23 hours 30 minutes',
    'Praça da Matriz, 100 - Centro',
    'Salão Paroquial São José',
    'https://images.unsplash.com/photo-1513104890138-7c749659a591?auto=format&fit=crop&w=1000&q=80',
    'd4e5f6a7-0004-4000-8000-000000000003',
    'approved',
    TRUE
) ON CONFLICT (id) DO NOTHING;

-- Evento 3: Festa da Padroeira / Quermesse (Exige aprovação -> Aguardando aprovação -> NÃO deve aparecer na agenda pública até ser aprovado!)
INSERT INTO events (
    id, title, description, event_type_id, community_id, organizing_pastoral_id,
    start_date, end_date, address, location_details,
    main_poster_url, created_by_user_id, status, is_public
) VALUES (
    '18a9b0c1-0008-4000-8000-000000000003',
    'Quermesse da Padroeira 2026',
    'Festa comunitária com barracas de comidas típicas, brincadeiras para crianças, música ao vivo e show de prêmios.',
    'f6a7b8c9-0006-4000-8000-000000000005', -- Quermesse
    'b2c3d4e5-0002-4000-8000-000000000002',
    'e5f6a7b8-0005-4000-8000-000000000001',
    CURRENT_TIMESTAMP + INTERVAL '20 days' + INTERVAL '18 hours',
    CURRENT_TIMESTAMP + INTERVAL '20 days' + INTERVAL '23 hours',
    'Rua das Palmeiras, 350 - Jardim Esperança',
    'Pátio e Salão Comunitário',
    'https://images.unsplash.com/photo-1533174072545-7a4b6ad7a6c3?auto=format&fit=crop&w=1000&q=80',
    'd4e5f6a7-0004-4000-8000-000000000003',
    'pending_approval',
    TRUE
) ON CONFLICT (id) DO NOTHING;

-- Registro de Auditoria Inicial do Sistema
INSERT INTO audit_logs (
    user_email, action, entity_name, entity_id, details, result
) VALUES (
    'sistema@paroquia.local',
    'INITIALIZE_DATABASE',
    'system',
    'genesis',
    'Banco de dados paroquial inicializado com sucesso com dados da Matriz e comunidades.',
    'SUCCESS'
);

