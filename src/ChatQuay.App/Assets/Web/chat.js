(function () {
  'use strict';

  const messagesElement = document.getElementById('messages');
  let autoScroll = true;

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
      const body = article.querySelector('.markdown');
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

  function createMessage(id, roleClass, roleLabel, html, meta, streaming, reasoningHtml, reasoningLabel) {
    const article = document.createElement('article');
    article.id = 'msg-' + id;
    article.className = 'message ' + (roleClass === 'user' ? 'user' : 'assistant');
    article.dataset.reasoningLabel = reasoningLabel || '';
    if (streaming) {
      article.classList.add('streaming');
    }

    article.appendChild(buildHeader(roleLabel, meta));

    if (reasoningHtml) {
      article.appendChild(createReasoning(reasoningHtml, reasoningLabel, streaming));
    }

    const body = document.createElement('div');
    body.className = 'markdown';
    body.innerHTML = html || '';
    article.appendChild(body);

    return article;
  }

  window.chatquay = {
    clear() {
      messagesElement.replaceChildren();
      autoScroll = true;
    },

    setLanguage(language) {
      document.documentElement.lang = language || 'en-US';
    },

    addMessage(id, roleClass, roleLabel, html, meta, streaming, reasoningHtml, reasoningLabel) {
      const existing = document.getElementById('msg-' + id);
      if (existing) {
        existing.remove();
      }

      const article = createMessage(id, roleClass, roleLabel, html, meta, streaming, reasoningHtml, reasoningLabel);
      messagesElement.appendChild(article);
      highlight(article);
      scrollIfNeeded(streaming);
    },

    updateMessage(id, html, reasoningHtml) {
      const article = document.getElementById('msg-' + id);
      if (!article) {
        return;
      }

      const body = article.querySelector('.markdown');
      if (!body) {
        return;
      }

      body.innerHTML = html || '';
      setReasoning(article, reasoningHtml, '');
      highlight(article);
      scrollIfNeeded(false);
    },

    endMessage(id, html, meta, reasoningHtml) {
      const article = document.getElementById('msg-' + id);
      if (!article) {
        return;
      }

      article.classList.remove('streaming');

      const body = article.querySelector('.markdown');
      if (body) {
        body.innerHTML = html || '';
      }

      setReasoning(article, reasoningHtml, '');
      setMeta(article, meta);
      highlight(article);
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
