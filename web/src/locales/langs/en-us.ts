const local: App.I18n.Schema = {
  system: {
    title: 'jzero-admin',
    updateTitle: 'System Version Update Notification',
    updateContent: 'A new version of the system has been detected. Do you want to refresh the page immediately?',
    updateConfirm: 'Refresh immediately',
    updateCancel: 'Later'
  },
  common: {
    action: 'Action',
    add: 'Add',
    addSuccess: 'Add Success',
    backToHome: 'Back to home',
    batchDelete: 'Batch Delete',
    cancel: 'Cancel',
    close: 'Close',
    check: 'Check',
    expandColumn: 'Expand Column',
    columnSetting: 'Column Setting',
    config: 'Config',
    confirm: 'Confirm',
    delete: 'Delete',
    deleteSuccess: 'Delete Success',
    confirmDelete: 'Are you sure you want to delete?',
    edit: 'Edit',
    editSuccess: 'Edit Success',
    editHomeSuccess: 'Edit Role Home Success',
    warning: 'Warning',
    error: 'Error',
    index: 'Index',
    keywordSearch: 'Please enter keyword',
    logout: 'Logout',
    logoutConfirm: 'Are you sure you want to log out?',
    lookForward: 'Coming soon',
    modify: 'Modify',
    modifySuccess: 'Modify Success',
    noData: 'No Data',
    operate: 'Operate',
    pleaseCheckValue: 'Please check whether the value is valid',
    refresh: 'Refresh',
    reset: 'Reset',
    search: 'Search',
    switch: 'Switch',
    tip: 'Tip',
    trigger: 'Trigger',
    update: 'Update',
    updateSuccess: 'Update Success',
    userCenter: 'User Center',
    yesOrNo: {
      yes: 'Yes',
      no: 'No'
    }
  },
  request: {
    logout: 'Logout user after request failed',
    logoutMsg: 'User status is invalid, please log in again',
    logoutWithModal: 'Pop up modal after request failed and then log out user',
    logoutWithModalMsg: 'User status is invalid, please log in again',
    refreshToken: 'The requested token has expired, refresh the token',
    tokenExpired: 'The requested token has expired'
  },
  theme: {
    themeSchema: {
      title: 'Theme Schema',
      light: 'Light',
      dark: 'Dark',
      auto: 'Follow System'
    },
    grayscale: 'Grayscale',
    colourWeakness: 'Colour Weakness',
    layoutMode: {
      title: 'Layout Mode',
      vertical: 'Vertical Menu Mode',
      horizontal: 'Horizontal Menu Mode',
      'vertical-mix': 'Vertical Mix Menu Mode',
      'horizontal-mix': 'Horizontal Mix menu Mode',
      reverseHorizontalMix: 'Reverse first level menus and child level menus position'
    },
    recommendColor: 'Apply Recommended Color Algorithm',
    recommendColorDesc: 'The recommended color algorithm refers to',
    themeColor: {
      title: 'Theme Color',
      primary: 'Primary',
      info: 'Info',
      success: 'Success',
      warning: 'Warning',
      error: 'Error',
      followPrimary: 'Follow Primary'
    },
    scrollMode: {
      title: 'Scroll Mode',
      wrapper: 'Wrapper',
      content: 'Content'
    },
    page: {
      animate: 'Page Animate',
      mode: {
        title: 'Page Animate Mode',
        fade: 'Fade',
        'fade-slide': 'Slide',
        'fade-bottom': 'Fade Zoom',
        'fade-scale': 'Fade Scale',
        'zoom-fade': 'Zoom Fade',
        'zoom-out': 'Zoom Out',
        none: 'None'
      }
    },
    fixedHeaderAndTab: 'Fixed Header And Tab',
    header: {
      height: 'Header Height',
      breadcrumb: {
        visible: 'Breadcrumb Visible',
        showIcon: 'Breadcrumb Icon Visible'
      }
    },
    tab: {
      visible: 'Tab Visible',
      cache: 'Tab Cache',
      height: 'Tab Height',
      mode: {
        title: 'Tab Mode',
        chrome: 'Chrome',
        button: 'Button'
      }
    },
    sider: {
      inverted: 'Dark Sider',
      width: 'Sider Width',
      collapsedWidth: 'Sider Collapsed Width',
      mixWidth: 'Mix Sider Width',
      mixCollapsedWidth: 'Mix Sider Collapse Width',
      mixChildMenuWidth: 'Mix Child Menu Width'
    },
    footer: {
      visible: 'Footer Visible',
      fixed: 'Fixed Footer',
      height: 'Footer Height',
      right: 'Right Footer'
    },
    watermark: {
      visible: 'Watermark Full Screen Visible',
      text: 'Watermark Text'
    },
    themeDrawerTitle: 'Theme Configuration',
    pageFunTitle: 'Page Function',
    configOperation: {
      copyConfig: 'Copy Config',
      copySuccessMsg: 'Copy Success, Please replace the variable "themeSettings" in "src/theme/settings.ts"',
      resetConfig: 'Reset Config',
      resetSuccessMsg: 'Reset Success'
    }
  },
  route: {
    login: 'Login',
    403: 'No Permission',
    404: 'Page Not Found',
    500: 'Server Error',
    'iframe-page': 'Iframe',
    home: 'Home',
    document: 'Document',
    document_project: 'Project Document',
    'document_project-link': 'Project Document(External Link)',
    document_vue: 'Vue Document',
    document_vite: 'Vite Document',
    document_unocss: 'UnoCSS Document',
    document_naive: 'Naive UI Document',
    document_antd: 'Ant Design Vue Document',
    'user-center': 'User Center',
    about: 'About',
    manage: 'System Manage',
    manage_user: 'User Manage',
    'manage_user-detail': 'User Detail',
    manage_role: 'Role Manage',
    manage_menu: 'Menu Manage',
    ai: 'AI Model',
    ai_provider: 'Provider Manage',
    ai_model: 'Model Manage',
    ai_grant: 'Grant Manage',
    ai_available: 'Available Models',
    ai_usage: 'Usage Logs',
    ai_agent: 'Agent Manage',
    ai_chat: 'Agent Chat',
    exception: 'Exception',
    exception_403: '403',
    exception_404: '404',
    exception_500: '500'
  },
  button: {
    manage: {
      user: {
        list: 'User List',
        add: 'Add User',
        edit: 'Edit User',
        delete: 'Delete User'
      },
      menu: {
        list: 'Menu List',
        add: 'Add Menu',
        edit: 'Edit Menu',
        delete: 'Delete Menu'
      },
      role: {
        list: 'Role List',
        add: 'Add Role',
        edit: 'Edit Role',
        delete: 'Delete Role'
      }
    },
    ai: {
      provider: {
        createProvider: 'Create Provider',
        updateProvider: 'Update Provider',
        updateProviderStatus: 'Toggle Provider Status',
        deleteProvider: 'Delete Provider'
      },
      model: {
        createModel: 'Create Model',
        updateModel: 'Update Model',
        deleteModel: 'Delete Model',
        testModel: 'Test Model'
      },
      grant: {
        createGrant: 'Create Grant',
        updateGrant: 'Update Grant',
        deleteGrant: 'Delete Grant',
        resetGrant: 'Reset Grant'
      }
    }
  },
  page: {
    login: {
      common: {
        loginOrRegister: 'Login / Register',
        usernamePlaceholder: 'Please enter user name',
        phonePlaceholder: 'Please enter phone number',
        codePlaceholder: 'Please enter verification code',
        emailPlaceholder: 'Please enter email',
        passwordPlaceholder: 'Please enter password',
        confirmPasswordPlaceholder: 'Please enter password again',
        codeLogin: 'Verification code login',
        confirm: 'Confirm',
        back: 'Back',
        registerSuccess: 'Register success',
        validateSuccess: 'Verification passed',
        loginSuccess: 'Login successfully',
        welcomeBack: 'Welcome back, {username} !'
      },
      pwdLogin: {
        title: 'Password Login',
        rememberMe: 'Remember me',
        forgetPassword: 'Forget password?',
        register: 'Register',
        otherAccountLogin: 'Other Account Login',
        otherLoginMode: 'Other Login Mode',
        superAdmin: 'Super Admin',
        admin: 'Admin',
        user: 'User'
      },
      codeLogin: {
        title: 'Verification {type} Code Login',
        emailType: 'Email',
        phoneType: 'Phone',
        getCode: 'Get verification code',
        reGetCode: 'Reacquire after {time}s',
        sendCodeSuccess: 'Verification code sent successfully',
        imageCodePlaceholder: 'Please enter image verification code'
      },
      register: {
        title: 'Register',
        agreement: 'I have read and agree to',
        protocol: '《User Agreement》',
        policy: '《Privacy Policy》'
      },
      resetPwd: {
        title: 'Reset Password'
      },
      bindWeChat: {
        title: 'Bind WeChat'
      }
    },
    about: {
      title: 'About',
      introduction: `jzero-admin builds the backend system based on jzero scaffolding and is equipped with code generation, and the front end is built based on soybean-admin.`,
      projectInfo: {
        title: 'Project Info',
        version: 'Version',
        latestBuildTime: 'Latest Build Time',
        githubLink: 'Github Link',
        previewLink: 'Preview Link'
      },
      prdDep: 'Production Dependency',
      devDep: 'Development Dependency'
    },
    home: {
      branchDesc:
        'For the convenience of everyone in developing and updating the merge, we have streamlined the code of the main branch, only retaining the homepage menu, and the rest of the content has been moved to the example branch for maintenance. The preview address displays the content of the example branch.',
      greeting: 'Good morning, {username}, today is another day full of vitality!',
      weatherDesc: 'Today is cloudy to clear, 20℃ - 25℃!',
      projectNews: {
        title: 'Project News',
        moreNews: 'More News',
        desc1: 'Created the open source project jzero on April 07, 2024!',
        desc2: 'Created the open source project jzero-admin on October 14, 2024!',
        desc3: 'Continuously improving and perfecting in 2025!',
        desc4: 'Created the open source project jzero-intellij on November 30, 2025!',
        desc5: 'Released jzero v1.0.0 on January 01, 2026!'
      },
      creativity: 'Creativity'
    },
    ai: {
      common: {
        unlimited: 'Unlimited',
        permanent: 'Permanent',
        enable: 'Enable',
        disable: 'Disable',
        supported: 'Supported',
        unsupported: 'Not Supported',
        resetPolicy: {
          never: 'Lifetime Quota',
          monthly: 'Monthly Reset',
          daily: 'Daily Reset'
        },
        subjectType: {
          role: 'Role',
          user: 'User'
        },
        targetType: {
          provider: 'Provider',
          model: 'Model'
        },
        protocol: {
          default: 'Default',
          responses: 'Responses',
          chat: 'Chat'
        },
        callStatus: {
          success: 'Success',
          failed: 'Failed',
          quotaExceeded: 'Quota Exceeded'
        },
        stream: {
          streaming: 'Streaming',
          sync: 'Sync'
        }
      },
      provider: {
        title: 'Provider Management',
        search: {
          code: 'Code',
          codePlaceholder: 'Please enter provider code',
          name: 'Name',
          namePlaceholder: 'Please enter provider name',
          driver: 'Driver Type',
          driverPlaceholder: 'Please select driver type',
          status: 'Status',
          statusPlaceholder: 'Please select status'
        },
        columns: {
          index: 'Index',
          code: 'Code',
          name: 'Name',
          driver: 'Driver Type',
          baseUrl: 'Base URL',
          apiKey: 'API Key',
          timeoutSec: 'Timeout (s)',
          modelCount: 'Model Count',
          status: 'Status',
          updateTime: 'Updated At',
          operate: 'Operate'
        },
        action: {
          edit: 'Edit',
          enable: 'Enable',
          disable: 'Disable',
          delete: 'Delete'
        },
        deleteWithModels: 'Models exist under this provider. Delete all models first.',
        statusUpdateSuccess: 'Status updated',
        form: {
          createTitle: 'Create Provider',
          editTitle: 'Edit Provider',
          code: 'Provider Code',
          codePlaceholder: 'e.g. volc-prod, anthropic-main',
          name: 'Display Name',
          namePlaceholder: 'Please enter display name',
          driver: 'Driver Type',
          driverPlaceholder: 'Please select driver type',
          baseUrl: 'Base URL',
          baseUrlPlaceholder: 'Leave blank to use the vendor default URL',
          apiKey: 'API Key',
          apiKeyPlaceholder: 'Please enter API Key',
          apiKeyEditPlaceholder: 'Leave blank or keep the mask to retain the existing key',
          timeoutSec: 'Request Timeout (s)',
          timeoutSecPlaceholder: 'Please enter timeout',
          status: 'Status',
          extraAuth: 'Extended Auth',
          extraAuthPlaceholder: 'JSON object, e.g. {"access_key":"","secret_key":""}',
          customHeaders: 'Custom Headers',
          customHeadersPlaceholder: 'JSON object, e.g. {"X-Custom-Header":"value"}',
          providerOptions: 'Provider Options',
          providerOptionsPlaceholder: 'JSON object, e.g. {"region":"cn-beijing"}',
          timeoutPositive: 'Timeout must be greater than 0',
          invalidJsonObject: 'Please enter a valid JSON object'
        }
      },
      model: {
        title: 'Model Management',
        search: {
          provider: 'Provider',
          providerPlaceholder: 'Please select a provider',
          code: 'Model Code',
          codePlaceholder: 'Please enter model code',
          name: 'Model Name',
          namePlaceholder: 'Please enter model name',
          protocol: 'API Protocol',
          protocolPlaceholder: 'Please select API protocol',
          function: 'Function',
          functionPlaceholder: 'Supports Function Calling',
          thinking: 'Thinking',
          thinkingPlaceholder: 'Supports Reasoning',
          vision: 'Vision',
          visionPlaceholder: 'Supports Image Input',
          prefixCache: 'Prefix Cache',
          prefixCachePlaceholder: 'Supports Prefix Cache',
          status: 'Status',
          statusPlaceholder: 'Please select status',
          driver: 'Driver Type',
          driverPlaceholder: 'Determined by provider'
        },
        columns: {
          index: 'Index',
          name: 'Model Name',
          code: 'Model Code',
          provider: 'Provider',
          modelName: 'Upstream Model',
          protocol: 'Protocol',
          contextWindow: 'Context Window',
          capabilities: 'Capabilities',
          status: 'Status',
          updateTime: 'Updated At',
          operate: 'Operate'
        },
        action: {
          test: 'Test',
          edit: 'Edit',
          delete: 'Delete'
        },
        deleteConfirm: 'Are you sure you want to delete?',
        deleteSuccess: 'Delete Success',
        testSuccess: 'Connectivity test passed in {latency}ms',
        testSuccessWithRequestId: 'Connectivity test passed in {latency}ms, RequestID: {requestId}',
        testFailedTitle: 'Connectivity Test Failed',
        unknownError: 'Unknown error',
        form: {
          createTitle: 'Create Model',
          editTitle: 'Edit Model',
          provider: 'Provider',
          providerPlaceholder: 'Please select a provider',
          code: 'Model Code',
          codePlaceholder: 'e.g. doubao-pro-chat',
          name: 'Display Name',
          namePlaceholder: 'Please enter display name',
          modelName: 'Upstream Model',
          modelNamePlaceholder: 'e.g. gpt-4o / ep-20241216xxxx',
          protocol: 'API Protocol',
          protocolPlaceholder: 'Please select API protocol',
          contextWindow: 'Context Window',
          contextWindowPositive: 'Context window must be greater than 0',
          maxOutputTokens: 'Max Output Tokens',
          maxOutputTokensPlaceholder: '0 uses the model default',
          function: 'Function Calling',
          thinking: 'Reasoning',
          vision: 'Image Input',
          prefixCache: 'Prefix Cache',
          temperature: 'Temperature',
          temperaturePlaceholder: '-1 uses the model default',
          temperatureInvalid: 'Temperature must be -1 or between 0 and 2',
          topP: 'Top P',
          topPPlaceholder: '-1 uses the model default',
          topPInvalid: 'Top P must be -1 or between 0 and 1',
          status: 'Status',
          serverTools: 'Built-in Tools',
          serverToolsPlaceholder: 'Comma-separated, e.g. web_search,code_execution',
          modelOptions: 'Model Options',
          modelOptionsPlaceholder: 'JSON object, e.g. {"enable_thinking":true}',
          invalidJsonObject: 'Please enter a valid JSON object'
        }
      },
      grant: {
        title: 'Permissions & Quotas',
        search: {
          subjectType: 'Subject Type',
          subjectTypePlaceholder: 'Please select subject type',
          subject: 'Subject',
          subjectPlaceholder: 'Please select a subject',
          targetType: 'Target Type',
          targetTypePlaceholder: 'Please select target type',
          target: 'Target',
          targetPlaceholder: 'Please select a target',
          status: 'Status',
          statusPlaceholder: 'Please select status'
        },
        columns: {
          index: 'Index',
          subject: 'Subject',
          target: 'Target',
          quota: 'Total Quota',
          used: 'Used',
          remaining: 'Remaining',
          resetPolicy: 'Reset Policy',
          expireTime: 'Expires At',
          status: 'Status',
          operate: 'Operate'
        },
        action: {
          edit: 'Edit',
          resetQuota: 'Reset Quota',
          revoke: 'Revoke'
        },
        resetConfirm: 'Are you sure you want to reset the used quota for this grant?',
        revokeConfirm: 'Are you sure you want to revoke this grant?',
        resetSuccess: 'Used quota has been reset',
        revokeSuccess: 'Grant revoked',
        form: {
          createTitle: 'Create Grant',
          editTitle: 'Edit Grant',
          subjectType: 'Subject Type',
          subjectTypePlaceholder: 'Please select subject type',
          subject: 'Subject',
          subjectPlaceholder: 'Please select a role/user',
          targetType: 'Target Type',
          targetTypePlaceholder: 'Please select target type',
          target: 'Target',
          targetPlaceholder: 'Please select a provider/model',
          quota: 'Quota (Million Tokens)',
          quotaPlaceholder: '-1 unlimited, 0 disabled, or a positive number',
          resetPolicy: 'Reset Policy',
          resetPolicyPlaceholder: 'Please select reset policy',
          expireTime: 'Expires At',
          expireTimePlaceholder: 'yyyy-MM-dd HH:mm:ss; leave blank for permanent',
          status: 'Status',
          currentStrategy: 'Current policy: {policy}, used {used} M',
          quotaRequired: 'Please enter quota',
          quotaInvalid: 'Quota must be -1 (unlimited), 0 (disabled), or a positive number',
          expireTimeInvalid: 'Time format must be yyyy-MM-dd HH:mm:ss'
        }
      },
      available: {
        title: 'My Available Models',
        columns: {
          modelName: 'Model Name',
          modelCode: 'Model Code',
          provider: 'Provider',
          driverProtocol: 'Driver / Protocol',
          contextWindow: 'Context Window',
          capabilities: 'Capabilities',
          grantSource: 'Grant Source',
          quota: 'Total Quota',
          used: 'Used',
          remaining: 'Remaining',
          availableStatus: 'Availability',
          resetPolicy: 'Reset Policy',
          expireTime: 'Expires At'
        },
        available: 'Available',
        exhausted: 'Quota Exhausted'
      },
      usage: {
        title: 'Usage Logs',
        statTitle: 'Token Usage Statistics',
        logsTitle: 'Call Logs',
        search: {
          modelCode: 'Model Code',
          modelCodePlaceholder: 'Please enter model code',
          agentCode: 'Agent Code',
          agentCodePlaceholder: 'Please enter agent code',
          status: 'Status',
          statusPlaceholder: 'Please select status',
          stream: 'Call Mode',
          streamPlaceholder: 'Please select call mode',
          startTime: 'Start Time',
          endTime: 'End Time',
          timePlaceholder: 'yyyy-MM-dd HH:mm:ss'
        },
        columns: {
          index: 'Index',
          model: 'Model',
          agent: 'Agent / Session',
          stream: 'Call Mode',
          totalTokens: 'Token Details',
          latency: 'Latency (ms)',
          status: 'Status',
          errorMsg: 'Failure Reason',
          createTime: 'Called At'
        },
        stats: {
          callCount: 'Total Calls',
          promptTokens: 'Input Tokens (M)',
          completionTokens: 'Output Tokens (M)',
          cachedTokens: 'Cached Tokens (M)',
          reasoningTokens: 'Reasoning Tokens (M)',
          totalTokens: 'Total Tokens (M)'
        },
        total: 'Total: {total}',
        inputOutput: 'Input {input} / Output {output}',
        cacheReasoning: 'Cached {cached} / Reasoning {reasoning}'
      },
      agent: {
        title: 'Agent Manage',
        notBound: 'No Model Bound',
        modelInvalid: 'Invalid',
        deleteWithSessions: 'Historical sessions will become read-only after deletion',
        columns: {
          index: '#',
          name: 'Name',
          description: 'Description',
          defaultModel: 'Default Model',
          sessionCount: 'Sessions',
          updateTime: 'Updated At',
          operate: 'Actions'
        },
        action: {
          chat: 'Chat',
          edit: 'Edit',
          delete: 'Delete'
        },
        search: {
          name: 'Name',
          namePlaceholder: 'Enter name',
          description: 'Description',
          descriptionPlaceholder: 'Enter description'
        },
        form: {
          createTitle: 'Create Agent',
          editTitle: 'Edit Agent',
          name: 'Name',
          namePlaceholder: 'Enter agent name',
          description: 'Description',
          descriptionPlaceholder: 'Enter agent description',
          systemPrompt: 'System Prompt',
          systemPromptPlaceholder: 'Enter system prompt (the only customizable item in this phase)',
          icon: 'Icon',
          iconPlaceholder: 'Icon URL (optional)',
          defaultModel: 'Default Model',
          defaultModelPlaceholder: 'Select default model (optional)'
        }
      },
      chat: {
        title: 'Agent Chat',
        agentList: 'My Agents',
        sessionList: 'Sessions',
        newSession: 'New Session',
        noAgent: 'No agent yet, create one in Agent Manage page',
        noSession: 'No session',
        readOnly: 'Read-only',
        readOnlyTip: 'Agent deleted, session is read-only',
        selectModel: 'Select model',
        selectSession: 'Select a session',
        emptyMessages: 'Send a message to start chatting',
        inputPlaceholder: 'Type a message, Enter to send',
        send: 'Send',
        stop: 'Stop',
        reasoningTitle: 'Reasoning',
        thinking: 'Thinking…',
        replyFailed: 'Reply failed',
        retry: 'Retry',
        modelEffectTip: 'Model switch takes effect on the next message'
      }
    },

    manage: {
      common: {
        status: {
          enable: 'Enable',
          disable: 'Disable'
        }
      },
      role: {
        title: 'Role List',
        roleName: 'Role Name',
        roleCode: 'Role Code',
        roleStatus: 'Role Status',
        roleDesc: 'Role Description',
        menuAuth: 'Menu Auth',
        buttonAuth: 'Button Auth',
        form: {
          roleName: 'Please enter role name',
          roleCode: 'Please enter role code',
          roleStatus: 'Please select role status',
          roleDesc: 'Please enter role description'
        },
        addRole: 'Add Role',
        editRole: 'Edit Role'
      },
      user: {
        title: 'User List',
        username: 'User Name',
        userGender: 'Gender',
        nickName: 'Nick Name',
        userPhone: 'Phone Number',
        userEmail: 'Email',
        userStatus: 'User Status',
        userRole: 'User Role',
        password: 'Password',
        form: {
          username: 'Please enter user name',
          userGender: 'Please select gender',
          nickName: 'Please enter nick name',
          userPhone: 'Please enter phone number',
          userEmail: 'Please enter email',
          userStatus: 'Please select user status',
          userRole: 'Please select user role',
          password: 'Please enter password'
        },
        addUser: 'Add User',
        editUser: 'Edit User',
        gender: {
          male: 'Male',
          female: 'Female'
        }
      },
      menu: {
        home: 'Home',
        title: 'Menu List',
        id: 'ID',
        parentId: 'Parent ID',
        menuType: 'Menu Type',
        menuName: 'Menu Name',
        routeName: 'Route Name',
        routePath: 'Route Path',
        pathParam: 'Path Param',
        layout: 'Layout Component',
        page: 'Page Component',
        i18nKey: 'I18n Key',
        icon: 'Icon',
        localIcon: 'Local Icon',
        iconTypeTitle: 'Icon Type',
        order: 'Order',
        constant: 'Constant',
        keepAlive: 'Keep Alive',
        href: 'Href',
        iframePage: 'Iframe Page Href',
        hideInMenu: 'Hide In Menu',
        activeMenu: 'Active Menu',
        multiTab: 'Multi Tab',
        fixedIndexInTab: 'Fixed Index In Tab',
        query: 'Query Params',
        button: 'Button',
        buttonCode: 'Button Code',
        buttonDesc: 'Button Desc',
        permission: 'permission',
        permissionCode: 'Permission Code',
        permissionDesc: 'Permission Desc',
        menuStatus: 'Menu Status',
        form: {
          home: 'Please select home',
          menuType: 'Please select menu type',
          menuName: 'Please enter menu name',
          routeName: 'Please enter route name',
          routePath: 'Please enter route path',
          pathParam: 'Please enter path param',
          page: 'Please select page component',
          layout: 'Please select layout component',
          i18nKey: 'Please enter i18n key',
          icon: 'Please enter iconify name',
          localIcon: 'Please enter local icon name',
          order: 'Please enter order',
          keepAlive: 'Please select whether to cache route',
          href: 'Please enter href',
          hideInMenu: 'Please select whether to hide menu',
          activeMenu: 'Please select route name of the highlighted menu',
          multiTab: 'Please select whether to support multiple tabs',
          fixedInTab: 'Please select whether to fix in the tab',
          fixedIndexInTab: 'Please enter the index fixed in the tab',
          queryKey: 'Please enter route parameter Key',
          queryValue: 'Please enter route parameter Value',
          button: 'Please select whether it is a button',
          buttonCode: 'Please enter button code',
          buttonDesc: 'Please enter button description',
          permissionCode: 'Please enter permission code',
          permissionDesc: 'Please enter permission description',
          menuStatus: 'Please select menu status'
        },
        addMenu: 'Add Menu',
        editMenu: 'Edit Menu',
        addChildMenu: 'Add Child Menu',
        addButton: 'Add Button',
        type: {
          directory: 'Directory',
          menu: 'Menu',
          button: 'Button'
        },
        iconType: {
          iconify: 'Iconify Icon',
          local: 'Local Icon'
        }
      }
    }
  },
  form: {
    required: 'Cannot be empty',
    username: {
      required: 'Please enter user name',
      invalid: 'User name format is incorrect'
    },
    phone: {
      required: 'Please enter phone number',
      invalid: 'Phone number format is incorrect'
    },
    pwd: {
      required: 'Please enter password',
      invalid: '6-18 characters, including letters, numbers, and underscores'
    },
    confirmPwd: {
      required: 'Please enter password again',
      invalid: 'The two passwords are inconsistent'
    },
    code: {
      required: 'Please enter verification code',
      invalid: 'Verification code format is incorrect'
    },
    email: {
      required: 'Please enter email',
      invalid: 'Email format is incorrect'
    }
  },
  dropdown: {
    closeCurrent: 'Close Current',
    closeOther: 'Close Other',
    closeLeft: 'Close Left',
    closeRight: 'Close Right',
    closeAll: 'Close All'
  },
  icon: {
    themeConfig: 'Theme Configuration',
    themeSchema: 'Theme Schema',
    lang: 'Switch Language',
    fullscreen: 'Fullscreen',
    fullscreenExit: 'Exit Fullscreen',
    reload: 'Reload Page',
    collapse: 'Collapse Menu',
    expand: 'Expand Menu',
    pin: 'Pin',
    unpin: 'Unpin'
  },
  datatable: {
    itemCount: 'Total {total} items'
  }
};

export default local;
