use chatquay::store::{Project, ProjectFile};
use gpui_kit::component::input::{Input, InputState};

use super::{panels::Confirm, *};

pub(super) struct ProjectView {
    pub project: Project,
    files: Vec<ProjectFile>,
    chats: Vec<Chat>,
    pending: bool,
}

pub(super) struct ProjectForm {
    pub id: Id,
    name: Entity<InputState>,
    instructions: Entity<TextareaState>,
    pending: bool,
}

impl Desktop {
    pub(super) fn open_project(&mut self, id: Id, window: &mut Window, cx: &mut Context<Self>) {
        self.show_panel(Panel::LoadingProject(id.clone()), window, cx);
        self.db(
            window,
            cx,
            {
                let id = id.clone();
                move |db| {
                    Ok(ProjectView {
                        project: db.project(&id)?,
                        files: db.project_files(&id)?,
                        chats: db.project_chats(&id, 0)?,
                        pending: false,
                    })
                }
            },
            move |this, result, _, _| {
                if !matches!(&this.panel, Some(Panel::LoadingProject(active)) if *active == id) {
                    return;
                }
                match result {
                    Ok(project) => this.panel = Some(Panel::Project(project)),
                    Err(error) => {
                        this.issue = Some(error.to_string());
                        this.panel = Some(Panel::Projects);
                    }
                }
            },
        );
        cx.notify();
    }

    fn edit_project(&mut self, project: Project, window: &mut Window, cx: &mut Context<Self>) {
        let name = cx.new(|cx| InputState::new(window, cx).default_value(project.name));
        let instructions = cx.new(|cx| {
            let mut state = TextareaState::new(window, cx).auto_grow(3, 8);
            state.set_value(project.instructions, window, cx);
            state
        });
        name.update(cx, |input, cx| input.focus(window, cx));
        self.panel = Some(Panel::EditProject(ProjectForm {
            id: project.id,
            name,
            instructions,
            pending: false,
        }));
        cx.notify();
    }

    fn save_project(&mut self, window: &Window, cx: &mut Context<Self>) {
        let Some(Panel::EditProject(form)) = &mut self.panel else {
            return;
        };
        let mut project = Project {
            id: form.id.clone(),
            name: form.name.read(cx).value().to_string(),
            instructions: form.instructions.read(cx).value().to_string(),
        };
        let id = project.id.clone();
        form.pending = true;
        self.db(
            window,
            cx,
            move |db| {
                db.save_project(&mut project)?;
                Ok(project.id)
            },
            move |this, result, window, cx| {
                if let Some(Panel::EditProject(form)) = &mut this.panel
                    && form.id == id
                {
                    form.pending = false;
                    match &result {
                        Ok(id) => this.open_project(id.clone(), window, cx),
                        Err(error) => this.issue = Some(error.to_string()),
                    }
                }
                if result.is_ok() {
                    this.refresh(window, cx);
                }
            },
        );
        cx.notify();
    }

    fn add_project_files(&mut self, id: Id, window: &Window, cx: &mut Context<Self>) {
        let picker = cx.prompt_for_paths(PathPromptOptions {
            files: true,
            directories: false,
            multiple: true,
            prompt: None,
        });
        cx.spawn_in(window, async move |view, cx| {
            let result = picker.await;
            view.update_in(cx, |this, window, cx| {
                match result {
                    Ok(Ok(Some(files))) => {
                        this.update_project_files(id, window, cx, move |db, id| {
                            let parts = files
                                .iter()
                                .map(|path| Part::attachment(path))
                                .collect::<Result<Vec<_>>>()?;
                            db.add_project_files(id, parts)
                        })
                    }
                    Ok(Ok(None)) => {}
                    Ok(Err(error)) => this.issue = Some(error.to_string()),
                    Err(error) => this.issue = Some(error.to_string()),
                }
                cx.notify();
            })
            .ok();
        })
        .detach();
    }

    fn update_project_files(
        &mut self,
        id: Id,
        window: &Window,
        cx: &mut Context<Self>,
        update: impl FnOnce(&mut Store, &str) -> Result<()> + Send + 'static,
    ) {
        let Some(Panel::Project(view)) = &mut self.panel else {
            return;
        };
        if view.project.id != id || view.pending {
            return;
        }
        view.pending = true;
        self.issue = None;
        self.db(
            window,
            cx,
            {
                let id = id.clone();
                move |db| {
                    update(db, &id)?;
                    db.project_files(&id)
                }
            },
            move |this, result, _, _| {
                if let Some(Panel::Project(view)) = &mut this.panel
                    && view.project.id == id
                {
                    view.pending = false;
                    match result {
                        Ok(files) => view.files = files,
                        Err(error) => this.issue = Some(error.to_string()),
                    }
                }
            },
        );
        cx.notify();
    }

    fn more_project_chats(&mut self, window: &Window, cx: &mut Context<Self>) {
        let Some(Panel::Project(view)) = &mut self.panel else {
            return;
        };
        let id = view.project.id.clone();
        let offset = view.chats.len();
        view.pending = true;
        self.db(
            window,
            cx,
            {
                let id = id.clone();
                move |db| db.project_chats(&id, offset)
            },
            move |this, result, _, _| {
                if let Some(Panel::Project(view)) = &mut this.panel
                    && view.project.id == id
                {
                    view.pending = false;
                    match result {
                        Ok(chats) => view.chats.extend(chats),
                        Err(error) => this.issue = Some(error.to_string()),
                    }
                }
            },
        );
        cx.notify();
    }

    fn move_to_project(
        &mut self,
        chat: Id,
        project: Option<Id>,
        window: &Window,
        cx: &mut Context<Self>,
    ) {
        let request = Some(chat.clone());
        if self.chat_busy(&request) {
            return;
        }
        self.preparing.insert(request.clone());
        self.panel = None;
        self.db(
            window,
            cx,
            move |db| {
                db.set_project(&chat, project.as_deref())?;
                db.chat(&chat)
            },
            move |this, result, window, cx| {
                this.preparing.remove(&request);
                if this.close_when_idle(window) {
                    return;
                }
                match result {
                    Ok(chat) => {
                        if this.chat_request.as_ref() == Some(&chat.id) {
                            this.selected = Some(chat);
                        }
                        this.refresh(window, cx);
                    }
                    Err(error) => this.issue = Some(error.to_string()),
                }
            },
        );
        cx.notify();
    }

    pub(super) fn project_picker(&self, moving: Option<&Id>, cx: &mut Context<Self>) -> AnyElement {
        vcol()
            .gap_2()
            .when(moving.is_none(), |col| {
                col.child(
                    hrow().justify_end().child(
                        Button::new("new-project")
                            .small()
                            .outline()
                            .label(self.t("New project…", "新建项目…"))
                            .icon(IconName::Plus)
                            .on_click(cx.listener(|this, _, window, cx| {
                                this.edit_project(Project::default(), window, cx);
                            })),
                    ),
                )
            })
            .when_some(moving.cloned(), |col, chat| {
                col.child(
                    button("no-project", self.t("No project", "无项目"))
                        .justify_start()
                        .on_click(cx.listener(move |this, _, window, cx| {
                            this.move_to_project(chat.clone(), None, window, cx)
                        })),
                )
            })
            .children(self.workspace.projects.iter().map(|project| {
                let id = project.id.clone();
                let moving = moving.cloned();
                button(
                    SharedString::from(format!("project:{id}")),
                    project.name.clone(),
                )
                .icon(IconName::Folder)
                .justify_start()
                .on_click(cx.listener(move |this, _, window, cx| {
                    if let Some(chat) = &moving {
                        this.move_to_project(chat.clone(), Some(id.clone()), window, cx);
                    } else {
                        this.open_project(id.clone(), window, cx);
                    }
                }))
            }))
            .when(
                self.workspace.projects.is_empty() && moving.is_none(),
                |col| {
                    col.child(
                        div()
                            .px_2()
                            .py_3()
                            .border_t_1()
                            .border_color(cx.theme().border)
                            .text_color(cx.theme().muted_foreground)
                            .child(self.t("No projects", "暂无项目")),
                    )
                },
            )
            .into_any_element()
    }

    pub(super) fn project_view(&self, view: &ProjectView, cx: &mut Context<Self>) -> AnyElement {
        let id = view.project.id.clone();
        let add_to = id.clone();
        let project = view.project.clone();
        let theme = cx.theme();
        vcol()
            .gap_3()
            .child(
                hrow()
                    .gap_2()
                    .flex_wrap()
                    .child(
                        Button::new("project-chat")
                            .outline()
                            .small()
                            .icon(IconName::Plus)
                            .label(self.t("New chat", "新对话"))
                            .on_click(cx.listener(move |this, _, window, cx| {
                                this.open_route(None, None, Some(id.clone()), window, cx)
                            })),
                    )
                    .child(
                        button("project-edit", self.t("Edit project…", "编辑项目…")).on_click(
                            cx.listener(move |this, _, window, cx| {
                                this.edit_project(project.clone(), window, cx)
                            }),
                        ),
                    ),
            )
            .child(
                vcol()
                    .gap_1()
                    .border_t_1()
                    .border_color(theme.border)
                    .pt_3()
                    .child(div().font_semibold().child(self.t("Conversations", "对话")))
                    .when(view.chats.is_empty(), |col| {
                        col.child(
                            div()
                                .py_2()
                                .text_color(theme.muted_foreground)
                                .child(self.t("No conversations", "暂无对话")),
                        )
                    })
                    .children(view.chats.iter().map(|chat| {
                        let chat = chat.clone();
                        button(
                            SharedString::from(format!("project-chat:{}", chat.id)),
                            if chat.title.is_empty() {
                                self.t("New chat", "新对话").to_owned()
                            } else {
                                chat.title.clone()
                            },
                        )
                        .justify_start()
                        .on_click(cx.listener(
                            move |this, _, window, cx| {
                                this.open(Some(chat.id.clone()), None, window, cx)
                            },
                        ))
                    }))
                    .when(
                        !view.chats.is_empty() && view.chats.len().is_multiple_of(64),
                        |col| {
                            col.child(
                                button("project-more", self.t("Load more", "加载更多"))
                                    .disabled(view.pending)
                                    .on_click(cx.listener(|this, _, window, cx| {
                                        this.more_project_chats(window, cx)
                                    })),
                            )
                        },
                    ),
            )
            .child(
                vcol()
                    .gap_2()
                    .border_t_1()
                    .border_color(theme.border)
                    .pt_3()
                    .child(
                        hrow()
                            .justify_between()
                            .child(
                                div()
                                    .font_semibold()
                                    .child(self.t("Project context", "项目资料")),
                            )
                            .child(
                                button(
                                    "add-project-files",
                                    self.t("Add text files…", "添加文本文件…"),
                                )
                                .icon(IconName::Plus)
                                .disabled(view.pending)
                                .on_click(cx.listener(
                                    move |this, _, window, cx| {
                                        this.add_project_files(add_to.clone(), window, cx)
                                    },
                                )),
                            ),
                    )
                    .when(!view.project.instructions.is_empty(), |col| {
                        col.child(
                            div()
                                .whitespace_normal()
                                .text_color(theme.muted_foreground)
                                .child(view.project.instructions.clone()),
                        )
                    })
                    .children(view.files.iter().map(|file| {
                        let id = view.project.id.clone();
                        let file_id = file.id.clone();
                        hrow()
                            .justify_between()
                            .gap_2()
                            .child(div().min_w_0().truncate().child(file.name.clone()))
                            .child(
                                icon_button(
                                    SharedString::from(format!("remove-project-file:{}", file.id)),
                                    IconName::Close,
                                    self.t("Remove file from project", "移除项目文件"),
                                )
                                .accessibility_label(format!(
                                    "{}: {}",
                                    self.t("Remove file", "移除文件"),
                                    file.name
                                ))
                                .disabled(view.pending)
                                .on_click(cx.listener(
                                    move |this, _, window, cx| {
                                        let file = file_id.clone();
                                        this.update_project_files(
                                            id.clone(),
                                            window,
                                            cx,
                                            move |db, id| db.remove_project_file(id, &file),
                                        )
                                    },
                                )),
                            )
                    })),
            )
            .into_any_element()
    }

    pub(super) fn project_form(&self, form: &ProjectForm, cx: &mut Context<Self>) -> AnyElement {
        let id = form.id.clone();
        vcol()
            .gap_3()
            .child(
                vcol().gap_1().child(self.t("Name", "名称")).child(
                    Input::new(&form.name)
                        .aria_label(self.t("Name", "名称"))
                        .disabled(form.pending),
                ),
            )
            .child(
                vcol().gap_1().child(self.t("Instructions", "指令")).child(
                    Textarea::new(&form.instructions)
                        .aria_label(self.t("Instructions", "指令"))
                        .disabled(form.pending),
                ),
            )
            .child(
                hrow()
                    .justify_between()
                    .when(!form.id.is_empty(), |row| {
                        row.child(
                            button("delete-project", self.t("Delete project…", "删除项目…"))
                                .disabled(form.pending)
                                .on_click(cx.listener(move |this, _, window, cx| {
                                    this.confirm_deletion(Confirm::Project(id.clone()), window, cx);
                                })),
                        )
                    })
                    .child(
                        Button::new("save-project")
                            .small()
                            .primary()
                            .label(self.t("Save", "保存"))
                            .disabled(form.pending)
                            .on_click(
                                cx.listener(|this, _, window, cx| this.save_project(window, cx)),
                            ),
                    ),
            )
            .into_any_element()
    }
}
