use super::*;

impl Desktop {
    pub(super) fn workspace_files(
        &self,
        pending: bool,
        saved: Option<&PathBuf>,
        cx: &mut Context<Self>,
    ) -> AnyElement {
        vcol()
            .gap_3()
            .when_some(self.path.as_ref(), |col, path| {
                col.child(
                    vcol()
                        .gap_1()
                        .child(
                            div()
                                .font_medium()
                                .child(self.t("Current workspace", "当前工作区")),
                        )
                        .child(
                            div()
                                .text_color(cx.theme().muted_foreground)
                                .child(path.display().to_string()),
                        ),
                )
            })
            .child(
                hrow()
                    .flex_wrap()
                    .gap_2()
                    .border_t_1()
                    .border_color(cx.theme().border)
                    .pt_3()
                    .child(
                        Button::new("backup")
                            .small()
                            .outline()
                            .label(self.t("Create backup…", "创建备份…"))
                            .disabled(pending)
                            .on_click(
                                cx.listener(|this, _, window, cx| this.create_backup(window, cx)),
                            ),
                    )
                    .child(
                        button("restore", self.t("Restore backup…", "恢复备份…"))
                            .disabled(pending)
                            .on_click(cx.listener(|this, _, window, cx| {
                                this.choose_workspace(true, window, cx)
                            })),
                    )
                    .child(
                        button("open-workspace", self.t("Open workspace…", "打开工作区…"))
                            .disabled(pending)
                            .on_click(cx.listener(|this, _, window, cx| {
                                this.choose_workspace(false, window, cx)
                            })),
                    ),
            )
            .when_some(saved, |col, path| {
                col.child(
                    div()
                        .text_color(cx.theme().muted_foreground)
                        .child(path.display().to_string()),
                )
            })
            .into_any_element()
    }

    fn create_backup(&mut self, window: &Window, cx: &mut Context<Self>) {
        self.flush_drafts(window, cx);
        let directory = documents_dir();
        let picker = cx.prompt_for_new_path(&directory, Some("ChatQuay-backup.sqlite"));
        self.issue = None;
        self.panel = Some(Panel::WorkspaceFiles {
            pending: true,
            saved: None,
        });
        cx.notify();
        cx.spawn_in(window, async move |this, cx| {
            let chosen = picker
                .await
                .map_err(anyhow::Error::from)
                .and_then(|result| result);
            this.update_in(cx, |view, window, cx| match chosen {
                Ok(Some(path)) => view.db(
                    window,
                    cx,
                    move |db| {
                        db.backup_to(&path)?;
                        Ok(Some(path))
                    },
                    |view, result, _, _| view.workspace_file_result(result),
                ),
                Ok(None) => view.workspace_file_result(Ok(None)),
                Err(error) => view.workspace_file_result(Err(error)),
            })
            .ok();
        })
        .detach();
    }

    fn choose_workspace(&mut self, restore: bool, window: &Window, cx: &mut Context<Self>) {
        let active = self.path.clone();
        let picker = cx.prompt_for_paths(PathPromptOptions {
            files: true,
            directories: false,
            multiple: false,
            prompt: None,
        });
        self.issue = None;
        self.panel = Some(Panel::WorkspaceFiles {
            pending: true,
            saved: None,
        });
        cx.notify();
        cx.spawn_in(window, async move |this, cx| {
            let result = async {
                let Some(source) = picker.await??.and_then(|paths| paths.into_iter().next()) else {
                    return Ok(None);
                };
                let destination = if restore {
                    let picker = this.update_in(cx, |_, _, cx| {
                        cx.prompt_for_new_path(&documents_dir(), Some("ChatQuay-restored.sqlite"))
                    })?;
                    let Some(path) = picker.await?? else {
                        return Ok(None);
                    };
                    Some(path)
                } else {
                    None
                };
                Ok::<_, anyhow::Error>(Some((source, destination)))
            }
            .await;
            this.update_in(cx, |view, window, cx| {
                match result {
                    Ok(Some((source, destination))) => view.db(
                        window,
                        cx,
                        move |_| {
                            let target = if let Some(destination) = destination {
                                Store::restore_backup(&source, &destination)?;
                                destination
                            } else {
                                if let Some(active) = active
                                    && active.canonicalize()? == source.canonicalize()?
                                {
                                    return Ok(Some(source));
                                }
                                Store::verify_backup(&source)?;
                                source
                            };
                            std::process::Command::new(std::env::current_exe()?)
                                .arg("--workspace")
                                .arg(&target)
                                .spawn()
                                .context("Could not open workspace")?;
                            Ok(Some(target))
                        },
                        |view, result, _, _| view.workspace_file_result(result),
                    ),
                    Ok(None) => view.workspace_file_result(Ok(None)),
                    Err(error) => view.workspace_file_result(Err(error)),
                }
                cx.notify();
            })
            .ok();
        })
        .detach();
    }

    fn workspace_file_result(&mut self, result: Result<Option<PathBuf>>) {
        if let Some(Panel::WorkspaceFiles { pending, saved }) = &mut self.panel {
            *pending = false;
            match result {
                Ok(path) => *saved = path,
                Err(error) => self.issue = Some(error.to_string()),
            }
        }
    }
}

fn documents_dir() -> PathBuf {
    directories::UserDirs::new()
        .and_then(|dirs| dirs.document_dir().map(ToOwned::to_owned))
        .unwrap_or_else(std::env::temp_dir)
}
