-- 智能体管理: 菜单 (智能体管理页 + 智能体对话页)
-- 页面菜单挂在 AI 目录 (114c8eb9-1263-4bcd-a922-eca9ca3094b4) 下, 并授予内置超级管理员角色 (R_SUPER)
-- 接口按创建者隔离仅 JWT 校验, 无需按钮权限码 (见 docs/需求文档/智能体管理/2.接口定义.md 通用约定)

DELETE FROM `manage_role_menu` WHERE `menu_uuid` IN (
    '5f1a2b3c-4d5e-6f70-8a9b-0c1d2e3f4a5b',
    '6f2b3c4d-5e6f-7a80-9b0c-1d2e3f4a5b6c',
    '704d5e6f-7a80-9ba1-9d3e-4f5a6b7c8d9e',
    '815e6f70-8a91-9cb2-9e4f-5a6b7c8d9e0f'
);
DELETE FROM `manage_menu` WHERE `uuid` IN (
    '5f1a2b3c-4d5e-6f70-8a9b-0c1d2e3f4a5b',
    '6f2b3c4d-5e6f-7a80-9b0c-1d2e3f4a5b6c',
    '704d5e6f-7a80-9ba1-9d3e-4f5a6b7c8d9e',
    '815e6f70-8a91-9cb2-9e4f-5a6b7c8d9e0f'
);

INSERT INTO `manage_menu` (`uuid`, `create_time`, `update_time`, `status`, `parent_uuid`, `menu_type`, `menu_name`, `hide_in_menu`, `active_menu`, `order`, `route_name`, `route_path`, `component`, `icon`, `icon_type`, `i18n_key`, `keep_alive`, `href`, `multi_tab`, `fixed_index_in_tab`, `query`, `permissions`, `constant`, `button_code`) VALUES
    ('5f1a2b3c-4d5e-6f70-8a9b-0c1d2e3f4a5b','2026-12-23 18:00:00','2026-12-23 18:00:00','1','114c8eb9-1263-4bcd-a922-eca9ca3094b4','2','智能体管理',0,'',6,'ai_agent','/ai/agent','view.ai_agent','mdi:robot-happy-outline','1','route.ai_agent',1,'',0,0,'[]','[]',0,''),
    ('6f2b3c4d-5e6f-7a80-9b0c-1d2e3f4a5b6c','2026-12-23 18:00:00','2026-12-23 18:00:00','1','114c8eb9-1263-4bcd-a922-eca9ca3094b4','2','智能体对话',0,'',7,'ai_chat','/ai/chat','view.ai_chat','mdi:chat-processing-outline','1','route.ai_chat',0,'',0,0,'[]','[]',0,''),
    ('704d5e6f-7a80-9ba1-9d3e-4f5a6b7c8d9e','2026-12-23 18:00:00','2026-12-23 18:00:00','1','5f1a2b3c-4d5e-6f70-8a9b-0c1d2e3f4a5b','3','新增智能体',0,'',0,'','','','','1','button.ai.agent.createAgent',0,'',0,0,'[]','[{"code":"v1:ai:createAgent","desc":"新增智能体"}]',0,'v1:ai:createAgent'),
    ('815e6f70-8a91-9cb2-9e4f-5a6b7c8d9e0f','2026-12-23 18:00:00','2026-12-23 18:00:00','1','5f1a2b3c-4d5e-6f70-8a9b-0c1d2e3f4a5b','3','删除智能体',0,'',1,'','','','','1','button.ai.agent.deleteAgent',0,'',0,0,'[]','[{"code":"v1:ai:deleteAgent","desc":"删除智能体"}]',0,'v1:ai:deleteAgent');

INSERT INTO `manage_role_menu` (`uuid`, `create_time`, `update_time`, `role_uuid`, `menu_uuid`, `is_home`) VALUES
    ('7a3c4d5e-6f70-8a90-9b1c-2d3e4f5a6b7c','2026-12-23 18:00:00','2026-12-23 18:00:00','1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d','5f1a2b3c-4d5e-6f70-8a9b-0c1d2e3f4a5b',0),
    ('8b4d5e6f-7a80-9ba0-9c2d-3e4f5a6b7c8d','2026-12-23 18:00:00','2026-12-23 18:00:00','1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d','6f2b3c4d-5e6f-7a80-9b0c-1d2e3f4a5b6c',0),
    ('926f7081-8a92-9dc3-9f50-6b7c8d9e0f1a','2026-12-23 18:00:00','2026-12-23 18:00:00','1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d','704d5e6f-7a80-9ba1-9d3e-4f5a6b7c8d9e',0),
    ('a3708192-8b93-9ed4-9061-7c8d9e0f1a2b','2026-12-23 18:00:00','2026-12-23 18:00:00','1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d','815e6f70-8a91-9cb2-9e4f-5a6b7c8d9e0f',0);
