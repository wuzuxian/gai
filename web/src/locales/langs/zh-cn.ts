const local: App.I18n.Schema = {
  system: {
    title: 'jzero-admin',
    updateTitle: '系统版本更新通知',
    updateContent: '检测到系统有新版本发布，是否立即刷新页面？',
    updateConfirm: '立即刷新',
    updateCancel: '稍后再说'
  },
  common: {
    action: '操作',
    add: '新增',
    addSuccess: '添加成功',
    backToHome: '返回首页',
    batchDelete: '批量删除',
    cancel: '取消',
    close: '关闭',
    check: '勾选',
    expandColumn: '展开列',
    columnSetting: '列设置',
    config: '配置',
    confirm: '确认',
    delete: '删除',
    deleteSuccess: '删除成功',
    confirmDelete: '确认删除吗？',
    edit: '编辑',
    editSuccess: '编辑成功',
    editHomeSuccess: '编辑角色首页成功',
    warning: '警告',
    error: '错误',
    index: '序号',
    keywordSearch: '请输入关键词搜索',
    logout: '退出登录',
    logoutConfirm: '确认退出登录吗？',
    lookForward: '敬请期待',
    modify: '修改',
    modifySuccess: '修改成功',
    noData: '无数据',
    operate: '操作',
    pleaseCheckValue: '请检查输入的值是否合法',
    refresh: '刷新',
    reset: '重置',
    search: '搜索',
    switch: '切换',
    tip: '提示',
    trigger: '触发',
    update: '更新',
    updateSuccess: '更新成功',
    userCenter: '个人中心',
    yesOrNo: {
      yes: '是',
      no: '否'
    }
  },
  request: {
    logout: '请求失败后登出用户',
    logoutMsg: '用户状态失效，请重新登录',
    logoutWithModal: '请求失败后弹出模态框再登出用户',
    logoutWithModalMsg: '用户状态失效，请重新登录',
    refreshToken: '请求的token已过期，刷新token',
    tokenExpired: 'token已过期'
  },
  theme: {
    themeSchema: {
      title: '主题模式',
      light: '亮色模式',
      dark: '暗黑模式',
      auto: '跟随系统'
    },
    grayscale: '灰色模式',
    colourWeakness: '色弱模式',
    layoutMode: {
      title: '布局模式',
      vertical: '左侧菜单模式',
      'vertical-mix': '左侧菜单混合模式',
      horizontal: '顶部菜单模式',
      'horizontal-mix': '顶部菜单混合模式',
      reverseHorizontalMix: '一级菜单与子级菜单位置反转'
    },
    recommendColor: '应用推荐算法的颜色',
    recommendColorDesc: '推荐颜色的算法参照',
    themeColor: {
      title: '主题颜色',
      primary: '主色',
      info: '信息色',
      success: '成功色',
      warning: '警告色',
      error: '错误色',
      followPrimary: '跟随主色'
    },
    scrollMode: {
      title: '滚动模式',
      wrapper: '外层滚动',
      content: '主体滚动'
    },
    page: {
      animate: '页面切换动画',
      mode: {
        title: '页面切换动画类型',
        'fade-slide': '滑动',
        fade: '淡入淡出',
        'fade-bottom': '底部消退',
        'fade-scale': '缩放消退',
        'zoom-fade': '渐变',
        'zoom-out': '闪现',
        none: '无'
      }
    },
    fixedHeaderAndTab: '固定头部和标签栏',
    header: {
      height: '头部高度',
      breadcrumb: {
        visible: '显示面包屑',
        showIcon: '显示面包屑图标'
      }
    },
    tab: {
      visible: '显示标签栏',
      cache: '缓存标签页',
      height: '标签栏高度',
      mode: {
        title: '标签栏风格',
        chrome: '谷歌风格',
        button: '按钮风格'
      }
    },
    sider: {
      inverted: '深色侧边栏',
      width: '侧边栏宽度',
      collapsedWidth: '侧边栏折叠宽度',
      mixWidth: '混合布局侧边栏宽度',
      mixCollapsedWidth: '混合布局侧边栏折叠宽度',
      mixChildMenuWidth: '混合布局子菜单宽度'
    },
    footer: {
      visible: '显示底部',
      fixed: '固定底部',
      height: '底部高度',
      right: '底部局右'
    },
    watermark: {
      visible: '显示全屏水印',
      text: '水印文本'
    },
    themeDrawerTitle: '主题配置',
    pageFunTitle: '页面功能',
    configOperation: {
      copyConfig: '复制配置',
      copySuccessMsg: '复制成功，请替换 src/theme/settings.ts 中的变量 themeSettings',
      resetConfig: '重置配置',
      resetSuccessMsg: '重置成功'
    }
  },
  route: {
    login: '登录',
    403: '无权限',
    404: '页面不存在',
    500: '服务器错误',
    'iframe-page': '外链页面',
    home: '首页',
    document: '文档',
    document_project: '项目文档',
    'document_project-link': '项目文档(外链)',
    document_vue: 'Vue文档',
    document_vite: 'Vite文档',
    document_unocss: 'UnoCSS文档',
    document_naive: 'Naive UI文档',
    document_antd: 'Ant Design Vue文档',
    'user-center': '个人中心',
    about: '关于',
    manage: '系统管理',
    manage_user: '用户管理',
    'manage_user-detail': '用户详情',
    manage_role: '角色管理',
    manage_menu: '菜单管理',
    ai: 'AI模型管理',
    ai_provider: '模型组管理',
    ai_model: '模型管理',
    ai_grant: '权限配额管理',
    ai_available: '可用模型',
    ai_usage: '调用记录',
    ai_agent: '智能体管理',
    ai_chat: '智能体对话',
    exception: '异常页',
    exception_403: '403',
    exception_404: '404',
    exception_500: '500'
  },
  button: {
    manage: {
      user: {
        list: '用户列表',
        add: '新增用户',
        delete: '删除用户',
        edit: '编辑用户'
      },
      menu: {
        list: '菜单列表',
        add: '新增菜单',
        delete: '删除菜单',
        edit: '编辑菜单'
      },
      role: {
        list: '角色列表',
        add: '新增角色',
        delete: '删除角色',
        edit: '编辑角色'
      }
    },
    ai: {
      provider: {
        createProvider: '新增模型组',
        updateProvider: '编辑模型组',
        updateProviderStatus: '启用/禁用模型组',
        deleteProvider: '删除模型组'
      },
      model: {
        createModel: '新增模型',
        updateModel: '编辑模型',
        deleteModel: '删除模型',
        testModel: '连通性测试模型'
      },
      grant: {
        createGrant: '新增授权',
        updateGrant: '编辑授权',
        deleteGrant: '撤销授权',
        resetGrant: '重置额度'
      }
    }
  },
  page: {
    login: {
      common: {
        loginOrRegister: '登录 / 注册',
        usernamePlaceholder: '请输入用户名',
        phonePlaceholder: '请输入手机号',
        codePlaceholder: '请输入验证码',
        emailPlaceholder: '请输入邮箱',
        passwordPlaceholder: '请输入密码',
        confirmPasswordPlaceholder: '请再次输入密码',
        codeLogin: '验证码登录',
        confirm: '确定',
        back: '返回',
        validateSuccess: '验证成功',
        registerSuccess: '注册成功',
        loginSuccess: '登录成功',
        welcomeBack: '欢迎回来，{username} ！'
      },
      pwdLogin: {
        title: '密码登录',
        rememberMe: '记住我',
        forgetPassword: '忘记密码？',
        register: '注册账号',
        otherAccountLogin: '其他账号登录',
        otherLoginMode: '其他登录方式',
        superAdmin: '超级管理员',
        admin: '管理员',
        user: '普通用户'
      },
      codeLogin: {
        emailType: '邮箱',
        phoneType: '手机号',
        title: '{type}验证码登录',
        getCode: '获取验证码',
        reGetCode: '{time}秒后重新获取',
        sendCodeSuccess: '验证码发送成功',
        imageCodePlaceholder: '请输入图片验证码'
      },
      register: {
        title: '注册账号',
        agreement: '我已经仔细阅读并接受',
        protocol: '《用户协议》',
        policy: '《隐私权政策》'
      },
      resetPwd: {
        title: '重置密码'
      },
      bindWeChat: {
        title: '绑定微信'
      }
    },
    about: {
      title: '关于',
      introduction: `jzero-admin 基于 jzero 脚手架搭建后台系统并配备代码生成, 前端基于 soybean-admin 搭建。`,
      projectInfo: {
        title: '项目信息',
        version: '版本',
        latestBuildTime: '最新构建时间',
        githubLink: 'Github 地址',
        previewLink: '预览地址'
      },
      prdDep: '生产依赖',
      devDep: '开发依赖'
    },
    home: {
      branchDesc:
        '为了方便大家开发和更新合并，我们对main分支的代码进行了精简，只保留了首页菜单，其余内容已移至example分支进行维护。预览地址显示的内容即为example分支的内容。',
      greeting: '早安，{username}, 今天又是充满活力的一天!',
      weatherDesc: '今日多云转晴，20℃ - 25℃!',
      projectNews: {
        title: '项目里程碑',
        moreNews: '更多动态',
        desc1: '2024 年 04 月 07 日创建了开源项目 jzero!',
        desc2: '2024 年 10 月 14 号创建了开源项目 jzero-admin!',
        desc3: '2025 年不断的改进完善ing!',
        desc4: '2025 年 11 月 30 号创建了开源项目 jzero-intellij!',
        desc5: '2026 年 01 月 01 号发布了 jzero v1.0.0!'
      },
      creativity: '创意'
    },
    ai: {
      common: {
        unlimited: '不限制',
        permanent: '永久有效',
        enable: '启用',
        disable: '禁用',
        supported: '支持',
        unsupported: '不支持',
        resetPolicy: {
          never: '永久总额度',
          monthly: '每月重置',
          daily: '每日重置'
        },
        subjectType: {
          role: '角色',
          user: '用户'
        },
        targetType: {
          provider: '模型组',
          model: '模型'
        },
        protocol: {
          default: '默认',
          responses: 'Responses',
          chat: 'Chat'
        },
        callStatus: {
          success: '成功',
          failed: '失败',
          quotaExceeded: '配额超限'
        },
        stream: {
          streaming: '流式',
          sync: '同步'
        }
      },
      provider: {
        title: '模型组管理',
        search: {
          code: '标识',
          codePlaceholder: '请输入提供商标识',
          name: '名称',
          namePlaceholder: '请输入提供商名称',
          driver: '驱动类型',
          driverPlaceholder: '请选择驱动类型',
          status: '状态',
          statusPlaceholder: '请选择状态'
        },
        columns: {
          index: '序号',
          code: '标识',
          name: '名称',
          driver: '驱动类型',
          baseUrl: '网关地址',
          apiKey: 'API Key',
          timeoutSec: '超时(秒)',
          modelCount: '模型数量',
          status: '状态',
          updateTime: '更新时间',
          operate: '操作'
        },
        action: {
          edit: '编辑',
          enable: '启用',
          disable: '禁用',
          delete: '删除'
        },
        deleteWithModels: '该模型组下存在模型，请先删除全部模型',
        statusUpdateSuccess: '状态更新成功',
        form: {
          createTitle: '新增模型组',
          editTitle: '编辑模型组',
          code: '提供商唯一标识',
          codePlaceholder: '如 volc-prod、anthropic-main',
          name: '展示名称',
          namePlaceholder: '请输入展示名称',
          driver: '驱动类型',
          driverPlaceholder: '请选择驱动类型',
          baseUrl: '网关地址',
          baseUrlPlaceholder: '留空使用厂商官方地址',
          apiKey: 'API Key',
          apiKeyPlaceholder: '请输入 API Key',
          apiKeyEditPlaceholder: '留空或保持掩码则保留原密钥',
          timeoutSec: '请求超时(秒)',
          timeoutSecPlaceholder: '请输入超时时间',
          status: '状态',
          extraAuth: '扩展鉴权',
          extraAuthPlaceholder: 'JSON 对象，如 {"access_key":"","secret_key":""}',
          customHeaders: '公共请求头',
          customHeadersPlaceholder: 'JSON 对象，如 {"X-Custom-Header":"value"}',
          providerOptions: '模型组参数',
          providerOptionsPlaceholder: 'JSON 对象，如 {"region":"cn-beijing"}',
          timeoutPositive: '超时时间必须大于 0',
          invalidJsonObject: '请输入合法的 JSON 对象'
        }
      },
      model: {
        title: '模型管理',
        search: {
          provider: '所属模型组',
          providerPlaceholder: '请选择模型组',
          code: '模型标识',
          codePlaceholder: '请输入模型标识',
          name: '模型名称',
          namePlaceholder: '请输入模型名称',
          protocol: '接口协议',
          protocolPlaceholder: '请选择接口协议',
          function: 'Function',
          functionPlaceholder: '支持Function',
          thinking: 'Thinking',
          thinkingPlaceholder: '支持深度思考',
          vision: 'Vision',
          visionPlaceholder: '支持图像输入',
          prefixCache: '前缀缓存',
          prefixCachePlaceholder: '支持前缀缓存',
          status: '状态',
          statusPlaceholder: '请选择状态',
          driver: '驱动类型',
          driverPlaceholder: '由模型组决定'
        },
        columns: {
          index: '序号',
          name: '模型名称',
          code: '模型标识',
          provider: '所属模型组',
          modelName: '上游模型名',
          protocol: '协议',
          contextWindow: '上下文窗口',
          capabilities: '能力',
          status: '状态',
          updateTime: '更新时间',
          operate: '操作'
        },
        action: {
          test: '测试',
          edit: '编辑',
          delete: '删除'
        },
        deleteConfirm: '确认删除吗？',
        deleteSuccess: '删除成功',
        testSuccess: '连通性测试通过，耗时 {latency}ms',
        testSuccessWithRequestId: '连通性测试通过，耗时 {latency}ms，RequestID: {requestId}',
        testFailedTitle: '连通性测试失败',
        unknownError: '未知错误',
        form: {
          createTitle: '新增模型',
          editTitle: '编辑模型',
          provider: '所属模型组',
          providerPlaceholder: '请选择模型组',
          code: '模型标识',
          codePlaceholder: '如 doubao-pro-chat',
          name: '展示名称',
          namePlaceholder: '请输入展示名称',
          modelName: '上游模型名',
          modelNamePlaceholder: '如 gpt-4o / ep-20241216xxxx',
          protocol: '接口协议',
          protocolPlaceholder: '请选择接口协议',
          contextWindow: '上下文窗口',
          contextWindowPositive: '上下文窗口必须大于 0',
          maxOutputTokens: '最大输出Token',
          maxOutputTokensPlaceholder: '0 表示模型默认',
          function: 'Function调用',
          thinking: '深度思考',
          vision: '图像输入',
          prefixCache: '前缀缓存',
          temperature: '采样温度',
          temperaturePlaceholder: '-1 表示模型默认',
          temperatureInvalid: 'temperature 需为 -1 或 0~2',
          topP: 'Top P',
          topPPlaceholder: '-1 表示模型默认',
          topPInvalid: 'topP 需为 -1 或 0~1',
          status: '状态',
          serverTools: '内置工具',
          serverToolsPlaceholder: '多个用英文逗号分隔，如 web_search,code_execution',
          modelOptions: '模型专属配置',
          modelOptionsPlaceholder: 'JSON 对象，如 {"enable_thinking":true}',
          invalidJsonObject: '请输入合法的 JSON 对象'
        }
      },
      grant: {
        title: '权限与配额管理',
        search: {
          subjectType: '主体类型',
          subjectTypePlaceholder: '请选择主体类型',
          subject: '主体',
          subjectPlaceholder: '请选择主体',
          targetType: '客体类型',
          targetTypePlaceholder: '请选择客体类型',
          target: '客体',
          targetPlaceholder: '请选择客体',
          status: '状态',
          statusPlaceholder: '请选择状态'
        },
        columns: {
          index: '序号',
          subject: '授权主体',
          target: '授权客体',
          quota: '总配额',
          used: '已用',
          remaining: '剩余',
          resetPolicy: '重置策略',
          expireTime: '过期时间',
          status: '状态',
          operate: '操作'
        },
        action: {
          edit: '编辑',
          resetQuota: '重置额度',
          revoke: '撤销'
        },
        resetConfirm: '确认清零该授权的已用额度吗？',
        revokeConfirm: '确认撤销该授权吗？',
        resetSuccess: '已清零已用额度',
        revokeSuccess: '撤销成功',
        form: {
          createTitle: '新增授权',
          editTitle: '编辑授权',
          subjectType: '主体类型',
          subjectTypePlaceholder: '请选择主体类型',
          subject: '授权主体',
          subjectPlaceholder: '请选择角色/用户',
          targetType: '客体类型',
          targetTypePlaceholder: '请选择客体类型',
          target: '授权客体',
          targetPlaceholder: '请选择模型组/模型',
          quota: '配额(百万Token)',
          quotaPlaceholder: '-1 不限制，0 禁止使用',
          resetPolicy: '重置策略',
          resetPolicyPlaceholder: '请选择重置策略',
          expireTime: '过期时间',
          expireTimePlaceholder: 'yyyy-MM-dd HH:mm:ss，留空表示永久有效',
          status: '状态',
          currentStrategy: '当前策略：{policy}，已用 {used} M',
          quotaRequired: '请输入配额',
          quotaInvalid: '配额只能为 -1（不限制）、0（禁止）或正数',
          expireTimeInvalid: '时间格式应为 yyyy-MM-dd HH:mm:ss'
        }
      },
      available: {
        title: '我的可用模型',
        columns: {
          modelName: '模型名称',
          modelCode: '模型标识',
          provider: '提供商',
          driverProtocol: '驱动/协议',
          contextWindow: '上下文窗口',
          capabilities: '能力矩阵',
          grantSource: '授权来源',
          quota: '总配额',
          used: '已用',
          remaining: '剩余',
          availableStatus: '可用状态',
          resetPolicy: '重置策略',
          expireTime: '过期时间'
        },
        available: '可调用',
        exhausted: '额度耗尽'
      },
      usage: {
        title: '调用记录',
        statTitle: 'Token 消耗统计',
        logsTitle: '调用记录',
        search: {
          modelCode: '模型标识',
          modelCodePlaceholder: '请输入模型标识',
          agentCode: 'Agent标识',
          agentCodePlaceholder: '请输入Agent标识',
          status: '状态',
          statusPlaceholder: '请选择状态',
          stream: '调用方式',
          streamPlaceholder: '请选择调用方式',
          startTime: '开始时间',
          endTime: '结束时间',
          timePlaceholder: 'yyyy-MM-dd HH:mm:ss'
        },
        columns: {
          index: '序号',
          model: '模型',
          agent: 'Agent/会话',
          stream: '调用方式',
          totalTokens: 'Token 明细',
          latency: '耗时(ms)',
          status: '状态',
          errorMsg: '失败原因',
          createTime: '调用时间'
        },
        stats: {
          callCount: '调用总次数',
          promptTokens: '输入 Token (百万)',
          completionTokens: '输出 Token (百万)',
          cachedTokens: '缓存命中 Token (百万)',
          reasoningTokens: '推理 Token (百万)',
          totalTokens: '总计 Token (百万)'
        },
        total: '总计：{total}',
        inputOutput: '输入 {input} / 输出 {output}',
        cacheReasoning: '缓存 {cached} / 推理 {reasoning}'
      },
      agent: {
        title: '智能体管理',
        notBound: '未绑定模型',
        modelInvalid: '已失效',
        deleteWithSessions: '删除后历史会话将转为只读',
        columns: {
          index: '序号',
          name: '名称',
          description: '描述',
          defaultModel: '默认模型',
          sessionCount: '会话数',
          updateTime: '更新时间',
          operate: '操作'
        },
        action: {
          chat: '对话',
          edit: '编辑',
          delete: '删除'
        },
        search: {
          name: '名称',
          namePlaceholder: '请输入名称',
          description: '描述',
          descriptionPlaceholder: '请输入描述'
        },
        form: {
          createTitle: '新增智能体',
          editTitle: '编辑智能体',
          name: '名称',
          namePlaceholder: '请输入智能体名称',
          description: '描述',
          descriptionPlaceholder: '请输入智能体描述',
          systemPrompt: '系统提示词',
          systemPromptPlaceholder: '请输入系统提示词（ReAct 智能体本期仅支持自定义此项）',
          icon: '图标',
          iconPlaceholder: '图标地址（可选）',
          defaultModel: '默认模型',
          defaultModelPlaceholder: '请选择默认模型（可选）'
        }
      },
      chat: {
        title: '智能体对话',
        agentList: '我的智能体',
        sessionList: '会话列表',
        newSession: '新建会话',
        noAgent: '暂无智能体，请先在智能体管理页创建',
        noSession: '暂无会话',
        readOnly: '只读',
        readOnlyTip: '智能体已删除，会话只读',
        selectModel: '选择模型',
        selectSession: '请选择会话',
        emptyMessages: '发送消息开始对话',
        inputPlaceholder: '输入消息，Enter 发送',
        send: '发送',
        stop: '停止',
        reasoningTitle: '思考过程',
        thinking: '思考中…',
        replyFailed: '回复失败',
        retry: '重试',
        modelEffectTip: '切换模型对下一条消息生效'
      }
    },

    manage: {
      common: {
        status: {
          enable: '启用',
          disable: '禁用'
        }
      },
      role: {
        title: '角色列表',
        roleName: '角色名称',
        roleCode: '角色编码',
        roleStatus: '角色状态',
        roleDesc: '角色描述',
        menuAuth: '菜单权限',
        buttonAuth: '按钮权限',
        form: {
          roleName: '请输入角色名称',
          roleCode: '请输入角色编码',
          roleStatus: '请选择角色状态',
          roleDesc: '请输入角色描述'
        },
        addRole: '新增角色',
        editRole: '编辑角色'
      },
      user: {
        title: '用户列表',
        username: '用户名',
        userGender: '性别',
        nickName: '昵称',
        userPhone: '手机号',
        userEmail: '邮箱',
        userStatus: '用户状态',
        userRole: '用户角色',
        password: '密码',
        form: {
          username: '请输入用户名',
          userGender: '请选择性别',
          nickName: '请输入昵称',
          userPhone: '请输入手机号',
          userEmail: '请输入邮箱',
          userStatus: '请选择用户状态',
          userRole: '请选择用户角色',
          password: '请输入密码'
        },
        addUser: '新增用户',
        editUser: '编辑用户',
        gender: {
          male: '男',
          female: '女'
        }
      },
      menu: {
        home: '首页',
        title: '菜单列表',
        id: 'ID',
        parentId: '父级菜单ID',
        menuType: '菜单类型',
        menuName: '菜单名称',
        routeName: '路由名称',
        routePath: '路由路径',
        pathParam: '路径参数',
        layout: '布局',
        page: '页面组件',
        i18nKey: '国际化key',
        icon: '图标',
        localIcon: '本地图标',
        iconTypeTitle: '图标类型',
        order: '排序',
        constant: '常量路由',
        keepAlive: '缓存路由',
        href: '外链',
        iframePage: 'iframe page 链接',
        hideInMenu: '隐藏菜单',
        activeMenu: '高亮的菜单',
        multiTab: '支持多页签',
        fixedIndexInTab: '固定在页签中的序号',
        query: '路由参数',
        button: '按钮',
        buttonCode: '按钮编码',
        buttonDesc: '按钮描述',
        permission: '权限标识',
        permissionCode: '权限编码',
        permissionDesc: '权限描述',
        menuStatus: '菜单状态',
        form: {
          home: '请选择首页',
          menuType: '请选择菜单类型',
          menuName: '请输入菜单名称',
          routeName: '请输入路由名称',
          routePath: '请输入路由路径',
          pathParam: '请输入路径参数',
          page: '请选择页面组件',
          layout: '请选择布局组件',
          i18nKey: '请输入国际化key',
          icon: '请输入图标',
          localIcon: '请选择本地图标',
          order: '请输入排序',
          keepAlive: '请选择是否缓存路由',
          href: '请输入外链',
          hideInMenu: '请选择是否隐藏菜单',
          activeMenu: '请选择高亮的菜单的路由名称',
          multiTab: '请选择是否支持多标签',
          fixedInTab: '请选择是否固定在页签中',
          fixedIndexInTab: '请输入固定在页签中的序号',
          queryKey: '请输入路由参数Key',
          queryValue: '请输入路由参数Value',
          button: '请选择是否按钮',
          buttonCode: '请输入按钮编码',
          buttonDesc: '请输入按钮描述',
          permissionCode: '请输入权限编码',
          permissionDesc: '请输入权限描述',
          menuStatus: '请选择菜单状态'
        },
        addMenu: '新增菜单',
        editMenu: '编辑菜单',
        addChildMenu: '添加下一级',
        addButton: '新增按钮',
        type: {
          directory: '目录',
          menu: '菜单',
          button: '按钮'
        },
        iconType: {
          iconify: 'iconify图标',
          local: '本地图标'
        }
      }
    }
  },
  form: {
    required: '不能为空',
    username: {
      required: '请输入用户名',
      invalid: '用户名格式不正确'
    },
    phone: {
      required: '请输入手机号',
      invalid: '手机号格式不正确'
    },
    pwd: {
      required: '请输入密码',
      invalid: '密码格式不正确，6-18位字符，包含字母、数字、下划线'
    },
    confirmPwd: {
      required: '请输入确认密码',
      invalid: '两次输入密码不一致'
    },
    code: {
      required: '请输入验证码',
      invalid: '验证码格式不正确'
    },
    email: {
      required: '请输入邮箱',
      invalid: '邮箱格式不正确'
    }
  },
  dropdown: {
    closeCurrent: '关闭',
    closeOther: '关闭其它',
    closeLeft: '关闭左侧',
    closeRight: '关闭右侧',
    closeAll: '关闭所有'
  },
  icon: {
    themeConfig: '主题配置',
    themeSchema: '主题模式',
    lang: '切换语言',
    fullscreen: '全屏',
    fullscreenExit: '退出全屏',
    reload: '刷新页面',
    collapse: '折叠菜单',
    expand: '展开菜单',
    pin: '固定',
    unpin: '取消固定'
  },
  datatable: {
    itemCount: '共 {total} 条'
  }
};

export default local;
