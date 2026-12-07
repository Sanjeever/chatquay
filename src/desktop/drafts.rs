use std::time::Duration;

use base64::{Engine, engine::general_purpose::STANDARD};
use chatquay::store::{StoredAttachment, StoredDraft};

use super::*;

#[derive(Clone, Default)]
pub(super) struct Draft {
    pub text: SharedString,
    pub files: Vec<Attachment>,
    pub edit: Option<i64>,
    pub retained: Vec<(usize, SharedString)>,
    pub previous: Option<Box<Draft>>,
    pub options: ChatOptions,
}

#[derive(Clone)]
pub(super) enum Attachment {
    File(PathBuf),
    Clipboard(Arc<gpui::Image>),
}

impl Attachment {
    pub fn name(&self, chinese: bool) -> SharedString {
        match self {
            Self::File(path) => path
                .file_name()
                .unwrap_or_default()
                .to_string_lossy()
                .into_owned()
                .into(),
            Self::Clipboard(_) => tr(chinese, "Pasted image", "粘贴的图片").into(),
        }
    }

    fn clipboard_data(image: &gpui::Image) -> Result<(String, String)> {
        anyhow::ensure!(
            image.bytes.len() <= 16 * 1024 * 1024,
            "Attachment exceeds 16 MiB"
        );
        let mime = match image.format {
            ImageFormat::Png => "image/png",
            ImageFormat::Jpeg => "image/jpeg",
            ImageFormat::Gif => "image/gif",
            ImageFormat::Webp => "image/webp",
            _ => anyhow::bail!("Unsupported clipboard image format"),
        };
        Ok((mime.into(), STANDARD.encode(&image.bytes)))
    }

    pub fn read(self) -> Result<Part> {
        match self {
            Self::File(path) => Part::attachment(&path),
            Self::Clipboard(image) => {
                let (mime, data) = Self::clipboard_data(&image)?;
                Ok(Part::Image {
                    name: "clipboard".into(),
                    mime,
                    data,
                })
            }
        }
    }
}

impl Draft {
    fn store(self) -> Result<StoredDraft> {
        Ok(StoredDraft {
            text: self.text.to_string(),
            files: self
                .files
                .into_iter()
                .map(|file| {
                    Ok(match file {
                        Attachment::File(path) => StoredAttachment::File(path),
                        Attachment::Clipboard(image) => {
                            let (mime, data) = Attachment::clipboard_data(&image)?;
                            StoredAttachment::Clipboard { mime, data }
                        }
                    })
                })
                .collect::<Result<_>>()?,
            edit: self.edit,
            retained: self
                .retained
                .into_iter()
                .map(|(i, name)| (i, name.to_string()))
                .collect(),
            previous: self
                .previous
                .map(|draft| draft.store().map(Box::new))
                .transpose()?,
            options: self.options,
        })
    }

    pub fn load(stored: StoredDraft) -> Result<Self> {
        Ok(Self {
            text: stored.text.into(),
            files: stored
                .files
                .into_iter()
                .map(|file| {
                    Ok(match file {
                        StoredAttachment::File(path) => Attachment::File(path),
                        StoredAttachment::Clipboard { mime, data } => {
                            let format = match mime.as_str() {
                                "image/png" => ImageFormat::Png,
                                "image/jpeg" => ImageFormat::Jpeg,
                                "image/gif" => ImageFormat::Gif,
                                "image/webp" => ImageFormat::Webp,
                                _ => anyhow::bail!("Unsupported clipboard image format"),
                            };
                            Attachment::Clipboard(Arc::new(gpui::Image::from_bytes(
                                format,
                                STANDARD.decode(data)?,
                            )))
                        }
                    })
                })
                .collect::<Result<_>>()?,
            edit: stored.edit,
            retained: stored
                .retained
                .into_iter()
                .map(|(i, name)| (i, name.into()))
                .collect(),
            previous: stored
                .previous
                .map(|draft| Self::load(*draft).map(Box::new))
                .transpose()?,
            options: stored.options,
        })
    }
}

impl Desktop {
    pub(super) fn draft_key(&self) -> Option<Id> {
        self.chat_request
            .clone()
            .or_else(|| self.new_project.as_ref().map(|id| format!("project:{id}")))
    }

    pub(super) fn draft_changed(&mut self, window: &Window, cx: &mut Context<Self>) {
        if self.path.is_none() || self.draft_reading {
            return;
        }
        self.draft.text = self.composer.read(cx).value();
        self.draft_changes
            .insert(self.draft_key(), self.draft.clone());
        self.draft_timer = Some(cx.spawn_in(window, async move |view, cx| {
            cx.background_executor()
                .timer(Duration::from_millis(300))
                .await;
            view.update_in(cx, |view, window, cx| {
                view.flush_drafts(window, cx);
            })
            .ok();
        }));
    }

    pub(super) fn flush_drafts(&mut self, window: &Window, cx: &mut Context<Self>) {
        self.draft_timer = None;
        if self.draft_saving || self.draft_changes.is_empty() {
            return;
        }
        let pending = std::mem::take(&mut self.draft_changes);
        let batch = pending.clone();
        self.draft_saving = true;
        self.db(
            window,
            cx,
            move |store| {
                let data = batch
                    .into_iter()
                    .map(|(chat, draft)| Ok((chat, draft.store()?)))
                    .collect::<Result<Vec<_>>>()?;
                store.save_drafts(data)
            },
            move |this, result, window, cx| {
                this.draft_saving = false;
                match result {
                    Ok(()) => {
                        this.flush_drafts(window, cx);
                        this.close_when_idle(window);
                    }
                    Err(error) => {
                        for (chat, draft) in pending {
                            this.draft_changes.entry(chat).or_insert(draft);
                        }
                        this.closing = false;
                        this.issue = Some(error.to_string());
                    }
                }
            },
        );
    }

    pub(super) fn load_chat_draft(&mut self, key: Id, window: &Window, cx: &mut Context<Self>) {
        self.draft_reading = true;
        self.db(
            window,
            cx,
            {
                let key = key.clone();
                move |store| store.draft(Some(&key))?.map(Draft::load).transpose()
            },
            move |this, result, window, cx| {
                if this.draft_key().as_ref() != Some(&key) || !this.draft_reading {
                    return;
                }
                this.draft_reading = false;
                match result {
                    Ok(Some(draft)) => this.set_draft(draft, window, cx),
                    Ok(None) => {}
                    Err(error) => this.issue = Some(error.to_string()),
                }
            },
        );
    }
}
