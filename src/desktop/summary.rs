use super::*;

impl Desktop {
    pub(super) fn open_context_summary(
        &mut self,
        chat: Chat,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        let request = chat.id.clone();
        self.show_panel(Panel::SummaryLoading(request.clone()), window, cx);
        self.db(
            window,
            cx,
            move |db| {
                let chat = db.chat(&chat.id)?;
                Ok((db.context_summary(&chat)?, chat))
            },
            move |this, result, window, cx| {
                if matches!(&this.panel, Some(Panel::SummaryLoading(id)) if *id == request) {
                    match result {
                        Ok((summary, chat)) => {
                            this.panel = Some(Panel::ContextSummary { chat, summary })
                        }
                        Err(error) => {
                            this.close_panel(window, cx);
                            this.issue = Some(error.to_string());
                        }
                    }
                }
            },
        );
        cx.notify();
    }

    pub(super) fn summarize_through(
        &mut self,
        through: i64,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        let Some((chat, path)) = self.selected.clone().zip(self.path.clone()) else {
            return;
        };
        let id = chat.id.clone();
        let request = Some(id.clone());
        if self.chat_busy(&request) || self.reply_limit_reached() {
            return;
        }
        let stop = CancellationToken::new();
        self.preparing.insert(request.clone());
        self.summary_jobs.insert(id.clone(), stop.clone());
        self.show_panel(Panel::SummaryLoading(id.clone()), window, cx);
        self.issue = None;
        let task = self.runtime.spawn(generation::summarize_context(
            path,
            chat.clone(),
            through,
            self.zh(),
            stop,
        ));
        cx.spawn_in(window, async move |view, cx| {
            let result = task
                .await
                .map_err(anyhow::Error::from)
                .and_then(|result| result);
            view.update_in(cx, |this, window, cx| {
                this.preparing.remove(&request);
                this.summary_jobs.remove(&id);
                if this.close_when_idle(window) {
                    return;
                }
                let open =
                    matches!(&this.panel, Some(Panel::SummaryLoading(active)) if *active == id);
                match result {
                    Ok(Some(summary)) if open => {
                        this.panel = Some(Panel::ContextSummary {
                            chat,
                            summary: Some(summary),
                        });
                    }
                    Err(error) => {
                        if open {
                            this.close_panel(window, cx);
                        }
                        this.replies.insert(id, error.to_string());
                    }
                    _ if open => this.close_panel(window, cx),
                    _ => {}
                }
                cx.notify();
            })
            .ok();
        })
        .detach();
        cx.notify();
    }

    pub(super) fn clear_context_summary(
        &mut self,
        chat: Chat,
        window: &Window,
        cx: &mut Context<Self>,
    ) {
        let request = Some(chat.id.clone());
        if self.chat_busy(&request) {
            return;
        }
        self.preparing.insert(request.clone());
        self.db(window, cx, {
            let chat = chat.clone();
            move |db| db.remove_context_summary(&chat)
        }, move |this, result, window, _| {
            this.preparing.remove(&request);
            if this.close_when_idle(window) { return }
            match result {
                Ok(()) => {
                    if matches!(&this.panel, Some(Panel::ContextSummary { chat: active, .. }) if active.id == chat.id) {
                        this.panel = Some(Panel::ContextSummary { chat, summary: None });
                    }
                }
                Err(error) => this.issue = Some(error.to_string()),
            }
        });
        cx.notify();
    }
}
