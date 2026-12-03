(function () {
  'use strict';

  const messagesElement = document.getElementById('messages');
  let autoScroll = true;

  function postToHost(payload) {
    if (window.chrome && window.chrome.webview && window.chrome.webview.postMessage) {
      window.chrome.webview.postMessage(payload);
      return;
    }

    if (typeof window.invokeCSharpAction === 'function') {
      window.invokeCSharpAction(payload);
    }
  }
  let actionLabels = {
    copy: 'Copy',
    edit: 'Edit',
    regenerate: 'Regenerate',
    delete: 'Delete'
  };

  function isNearBottom() {
    return window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 120;
  }

  window.addEventListener('scroll', function () {
    autoScroll = isNearBottom();
  }, { passive: true });

  function scrollIfNeeded(force) {
    if (force || autoScroll) {
      window.scrollTo(0, document.documentElement.scrollHeight);
      autoScroll = true;
    }
  }

  function highlight(root) {
    if (typeof hljs === 'undefined') {
      return;
    }

    root.querySelectorAll('pre code:not([data-highlighted])').forEach(function (block) {
      block.dataset.highlighted = 'yes';
      if (!block.className) {
        return;
      }

      try {
        hljs.highlightElement(block);
      } catch (error) {
        // Unknown languages are left as plain text.
      }
    });
  }

  function renderMath(root) {
    if (typeof renderMathInElement === 'undefined') {
      return;
    }

    try {
      renderMathInElement(root, {
        delimiters: [
          { left: '$$', right: '$$', display: true },
          { left: '\\[', right: '\\]', display: true },
          { left: '\\(', right: '\\)', display: false },
          { left: '$', right: '$', display: false }
        ],
        throwOnError: false
      });
    } catch (error) {
      // Malformed formulas stay as plain text.
    }
  }

  function renderMermaid(root) {
    if (typeof mermaid === 'undefined') {
      return;
    }

    const nodes = [];
    root.querySelectorAll('pre code.language-mermaid').forEach(function (code) {
      const pre = code.parentElement;
      if (!pre) {
        return;
      }

      const container = document.createElement('div');
      container.className = 'mermaid';
      container.textContent = code.textContent;
      pre.replaceWith(container);
      nodes.push(container);
    });

    if (nodes.length === 0) {
      return;
    }

    try {
      mermaid.run({ nodes: nodes }).catch(function () {
        // Invalid diagrams keep their source text.
      });
    } catch (error) {
      // Invalid diagrams keep their source text.
    }
  }

  function renderRichContent(root) {
    renderMath(root);
    renderMermaid(root);
  }

  if (typeof mermaid !== 'undefined') {
    try {
      mermaid.initialize({
        startOnLoad: false,
        securityLevel: 'strict',
        theme: window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'default'
      });
    } catch (error) {
      // Mermaid stays disabled if initialization fails.
    }
  }

  function buildHeader(roleLabel, meta) {
    const header = document.createElement('div');
    header.className = 'message-header';

    const role = document.createElement('span');
    role.className = 'role';
    role.textContent = roleLabel || '';
    header.appendChild(role);

    if (meta) {
      const metaElement = document.createElement('span');
      metaElement.className = 'meta';
      metaElement.textContent = meta;
      header.appendChild(metaElement);
    }

    return header;
  }

  function setMeta(article, meta) {
    const header = article.querySelector('.message-header');
    if (!header) {
      return;
    }

    let metaElement = header.querySelector('.meta');
    if (!meta) {
      if (metaElement) {
        metaElement.remove();
      }
      return;
    }

    if (!metaElement) {
      metaElement = document.createElement('span');
      metaElement.className = 'meta';
      header.appendChild(metaElement);
    }

    metaElement.textContent = meta;
  }

  function createReasoning(html, label, open) {
    const details = document.createElement('details');
    details.className = 'reasoning';
    if (open) {
      details.open = true;
    }

    const summary = document.createElement('summary');
    summary.textContent = label || 'Reasoning';
    details.appendChild(summary);

    const body = document.createElement('div');
    body.className = 'reasoning-body markdown';
    body.innerHTML = html || '';
    details.appendChild(body);

    return details;
  }

  function setReasoning(article, html, label) {
    const existing = article.querySelector('details.reasoning');
    if (!html) {
      if (existing) {
        existing.remove();
      }
      return;
    }

    if (!existing) {
      const reasoning = createReasoning(
        html,
        label || article.dataset.reasoningLabel,
        true);
      const body = article.querySelector('.message-body');
      article.insertBefore(reasoning, body);
      return;
    }

    const body = existing.querySelector('.reasoning-body');
    if (body) {
      body.innerHTML = html;
    }

    const summary = existing.querySelector('summary');
    if (summary && label) {
      summary.textContent = label;
    }
  }

  function createToolCalls(html, label, open) {
    const details = document.createElement('details');
    details.className = 'tool-calls';
    if (open) {
      details.open = true;
    }

    const summary = document.createElement('summary');
    summary.textContent = label || 'Tools';
    details.appendChild(summary);

    const body = document.createElement('div');
    body.className = 'tool-calls-body';
    body.innerHTML = html || '';
    details.appendChild(body);

    return details;
  }

  function setToolCalls(article, html, label) {
    const existing = article.querySelector('details.tool-calls');
    if (!html) {
      if (existing) {
        existing.remove();
      }
      return;
    }

    if (!existing) {
      const tools = createToolCalls(
        html,
        label || article.dataset.toolsLabel,
        article.classList.contains('streaming'));
      const anchor = article.querySelector('details.reasoning') ||
        article.querySelector('.message-body');
      article.insertBefore(tools, anchor);
      return;
    }

    const body = existing.querySelector('.tool-calls-body');
    if (body) {
      body.innerHTML = html;
    }

    const summary = existing.querySelector('summary');
    if (summary && label) {
      summary.textContent = label;
    }
  }

  function buildActions(isUser) {
    const actions = document.createElement('div');
    actions.className = 'message-actions';

    const definitions = [['copy', actionLabels.copy]];
    if (isUser) {
      definitions.push(['edit', actionLabels.edit]);
    } else {
      definitions.push(['regenerate', actionLabels.regenerate]);
    }
    definitions.push(['delete', actionLabels.delete]);

    definitions.forEach(function (definition) {
      const button = document.createElement('button');
      button.type = 'button';
      button.dataset.action = definition[0];
      button.textContent = definition[1];
      actions.appendChild(button);
    });

    return actions;
  }

  function createMessage(id, roleClass, roleLabel, html, meta, streaming, reasoningHtml, reasoningLabel, toolsHtml, toolsLabel) {
    const article = document.createElement('article');
    article.id = 'msg-' + id;
    article.className = 'message ' + (roleClass === 'user' ? 'user' : 'assistant');
    article.dataset.messageId = id;
    article.dataset.reasoningLabel = reasoningLabel || '';
    article.dataset.toolsLabel = toolsLabel || '';
    if (streaming) {
      article.classList.add('streaming');
    }

    const header = buildHeader(roleLabel, meta);
    if (!streaming) {
      header.appendChild(buildActions(roleClass === 'user'));
    }
    article.appendChild(header);

    if (toolsHtml) {
      article.appendChild(createToolCalls(toolsHtml, toolsLabel, streaming));
    }

    if (reasoningHtml) {
      article.appendChild(createReasoning(reasoningHtml, reasoningLabel, streaming));
    }

    const body = document.createElement('div');
    body.className = 'message-body markdown';
    body.innerHTML = html || '';
    article.appendChild(body);

    return article;
  }

  function fallbackCopy(text) {
    const area = document.createElement('textarea');
    area.value = text;
    area.style.position = 'fixed';
    area.style.opacity = '0';
    document.body.appendChild(area);
    area.select();
    try {
      document.execCommand('copy');
    } finally {
      area.remove();
    }
  }

  function copyMessage(article) {
    const body = article.querySelector('.message-body');
    const text = body ? body.innerText : '';
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).catch(function () {
        fallbackCopy(text);
      });
      return;
    }

    fallbackCopy(text);
  }

  messagesElement.addEventListener('click', function (event) {
    const anchor = event.target.closest('a[href]');
    if (anchor) {
      event.preventDefault();
      postToHost({ type: 'open-link', href: anchor.href });
      return;
    }

    const button = event.target.closest('button[data-action]');
    if (!button) {
      return;
    }

    const article = button.closest('.message');
    if (!article) {
      return;
    }

    const action = button.dataset.action;
    if (action === 'copy') {
      copyMessage(article);
      return;
    }

    postToHost({
      type: 'message-action',
      action: action,
      id: article.dataset.messageId
    });
  });

  window.chatquay = {
    clear() {
      messagesElement.replaceChildren();
      autoScroll = true;
    },

    setLanguage(language) {
      document.documentElement.lang = language || 'en-US';
    },

    setTheme(theme) {
      if (theme === 'light' || theme === 'dark') {
        document.documentElement.dataset.theme = theme;
      } else {
        delete document.documentElement.dataset.theme;
      }
    },

    setActionLabels(copy, edit, regenerate, remove) {
      actionLabels = {
        copy: copy || actionLabels.copy,
        edit: edit || actionLabels.edit,
        regenerate: regenerate || actionLabels.regenerate,
        delete: remove || actionLabels.delete
      };

      messagesElement.querySelectorAll('.message-actions button').forEach(function (button) {
        const label = actionLabels[button.dataset.action];
        if (label) {
          button.textContent = label;
        }
      });
    },

    addMessage(id, roleClass, roleLabel, html, meta, streaming, reasoningHtml, reasoningLabel, toolsHtml, toolsLabel) {
      const existing = document.getElementById('msg-' + id);
      if (existing) {
        existing.remove();
      }

      const article = createMessage(id, roleClass, roleLabel, html, meta, streaming, reasoningHtml, reasoningLabel, toolsHtml, toolsLabel);
      messagesElement.appendChild(article);
      highlight(article);
      if (!streaming) {
        renderRichContent(article);
      }
      scrollIfNeeded(streaming);
    },

    updateMessage(id, html, reasoningHtml, toolsHtml) {
      const article = document.getElementById('msg-' + id);
      if (!article) {
        return;
      }

      const body = article.querySelector('.message-body');
      if (!body) {
        return;
      }

      body.innerHTML = html || '';
      setToolCalls(article, toolsHtml, '');
      setReasoning(article, reasoningHtml, '');
      highlight(article);
      scrollIfNeeded(false);
    },

    endMessage(id, html, meta, reasoningHtml, toolsHtml) {
      const article = document.getElementById('msg-' + id);
      if (!article) {
        return;
      }

      article.classList.remove('streaming');

      const body = article.querySelector('.message-body');
      if (body) {
        body.innerHTML = html || '';
      }

      setToolCalls(article, toolsHtml, '');
      setReasoning(article, reasoningHtml, '');
      setMeta(article, meta);
      highlight(article);
      renderRichContent(article);
      scrollIfNeeded(false);
    },

    removeMessage(id) {
      const article = document.getElementById('msg-' + id);
      if (article) {
        article.remove();
      }
    },

    scrollToBottom() {
      scrollIfNeeded(true);
    }
  };
})();
