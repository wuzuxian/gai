# logic实现规则：不允许在logics包中手动新增任何go文件,实现的时候只补全生成的logic文件函数。不要为了复用而把逻辑单独拆成单独的函数。
# api文件中禁止使用interface{}这样的黑魔法，json类型使用string字符串表示并添加注释即可
# webui实现时国际化需要时需要将页面中的按钮，搜索栏和列名都要配置国际化。

# manager层依赖规则：agentmanager/modelmanager等manager包的数据库操作依赖统一注入model.Model集合（svcCtx.Model），不得逐个注入具体model（如AiAgentsModel），保证后续新增表操作时无需修改构造函数。原生SQL（如乐观锁、专用更新语句）下沉到对应model包的自定义方法中，不在manager里直接持有SqlConn。
# logic共享函数规则：logics包内被多个logic文件依赖的函数（如fillAgentRecord、mapAgentError等）统一提取到共享文件（如agent_comment.go）中；仅单个logic文件使用的函数保留在该文件内，不提取。功能类似的函数（如功能重复的错误映射函数）应合并为一个，通过参数或错误类型区分差异，减少重复定义。
# 错误文案规则：错误映射时按具体错误类型细化文案（如"智能体不存在"/"会话不存在"），禁止笼统的"资源不存在"，用户需明确知道哪个资源不存在。
