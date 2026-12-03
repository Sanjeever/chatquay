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

  function createMessage(id, roleClass, roleLabel, html, meta, streaming) {
    const article = document.createElement('article');
    article.id = 'msg-' + id;
    article.className = 'message ' + (roleClass === 'user' ? 'user' : 'assistant');
    if (streaming) {
      article.classList.add('streaming');
    }

    article.appendChild(buildHeader(roleLabel, meta));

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

    addMessage(id, roleClass, roleLabel, html, meta, streaming) {
      const existing = document.getElementById('msg-' + id);
      if (existing) {
        existing.remove();
      }

      const article = createMessage(id, roleClass, roleLabel, html, meta, streaming);
      messagesElement.appendChild(article);
      highlight(article);
      scrollIfNeeded(streaming);
    },

    updateMessage(id, html) {
      const article = document.getElementById('msg-' + id);
      if (!article) {
        return;
      }

      const body = article.querySelector('.markdown');
      if (!body) {
        return;
      }

      body.innerHTML = html || '';
      highlight(article);
      scrollIfNeeded(false);
    },

    endMessage(id, html, meta) {
      const article = document.getElementById('msg-' + id);
      if (!article) {
        return;
      }

      article.classList.remove('streaming');

      const body = article.querySelector('.markdown');
      if (body) {
        body.innerHTML = html || '';
      }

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
