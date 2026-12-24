import { useState } from "preact/hooks";
import api from "../api";
import { to } from "../utils";
import { useI18n } from "../i18n";
import type { Feed } from "../api-types";
import Icon from "./Icon";
import Modal from "./Modal";
import { showToast } from "./Toast";

const ICON_SIZE = 64;

function imageToPng(img: HTMLImageElement): string {
  const canvas = document.createElement("canvas");
  canvas.width = ICON_SIZE;
  canvas.height = ICON_SIZE;
  const ctx = canvas.getContext("2d");
  if (!ctx) return "";
  const scale = Math.min(ICON_SIZE / img.width, ICON_SIZE / img.height);
  const w = Math.max(1, Math.round(img.width * scale));
  const h = Math.max(1, Math.round(img.height * scale));
  ctx.drawImage(img, Math.round((ICON_SIZE - w) / 2), Math.round((ICON_SIZE - h) / 2), w, h);
  return canvas.toDataURL("image/png");
}

function emojiToPng(emoji: string): string {
  const canvas = document.createElement("canvas");
  canvas.width = ICON_SIZE;
  canvas.height = ICON_SIZE;
  const ctx = canvas.getContext("2d");
  if (!ctx) return "";
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.font = `52px "Apple Color Emoji", "Segoe UI Emoji", "Noto Color Emoji", sans-serif`;
  ctx.fillText(emoji, ICON_SIZE / 2, ICON_SIZE / 2 + 2);
  return canvas.toDataURL("image/png");
}

function readImageFile(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => {
      const img = new window.Image();
      img.onload = () => resolve(imageToPng(img));
      img.onerror = () => reject(new Error("Invalid image"));
      img.src = String(reader.result);
    };
    reader.onerror = () => reject(reader.error ?? new Error("Failed to read image"));
    reader.readAsDataURL(file);
  });
}

interface FeedIconPickerProps {
  feed: Feed;
  onClose: () => void;
  onSaved: (feedId: number, icon: string | null) => void;
}

export default function FeedIconPicker({ feed, onClose, onSaved }: FeedIconPickerProps) {
  const { t } = useI18n();
  const [preview, setPreview] = useState<string | null>(feed.icon ?? null);
  const [emoji, setEmoji] = useState("");
  const [saving, setSaving] = useState(false);

  const onEmojiInput = (value: string) => {
    setEmoji(value);
    const trimmed = value.trim();
    if (trimmed) setPreview(emojiToPng(trimmed));
  };

  const onFileChange = async (e: Event) => {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    try {
      const data = await readImageFile(file);
      setEmoji("");
      setPreview(data);
    } catch (err) {
      showToast({ title: "fail_save_feed", description: err as Error }, { level: "fail" });
    }
  };

  const save = async () => {
    setSaving(true);
    const [err] = await to(api.feeds.update(feed.id, { icon: preview }));
    setSaving(false);
    if (err) {
      showToast({ title: "fail_save_feed", description: err }, { level: "fail" });
      return;
    }
    onSaved(feed.id, preview);
  };

  return (
    <Modal open={true} onHide={onClose}>
      <div className="p-3 d-flex flex-column gap-2">
        <div className="d-flex align-items-center justify-content-between">
          <strong>{t("change_icon")}</strong>
          <button type="button" className="c-button-link" aria-label={t("cancel")} onClick={onClose}>
            <Icon name="x" />
          </button>
        </div>
        <div className="d-flex align-items-center gap-3">
          <div
            className="d-flex align-items-center justify-content-center flex-shrink-0"
            style={{
              width: "3rem",
              height: "3rem",
              border: "1px solid var(--v-border-color)",
              borderRadius: "6px",
            }}>
            {preview ? (
              <img
                src={preview}
                alt=""
                style={{ width: "2rem", height: "2rem", objectFit: "contain" }}
              />
            ) : (
              <Icon name="rss" />
            )}
          </div>
          <div className="min-w-0">
            <div className="text-truncate">{feed.title}</div>
            <div className="small text-muted">{t("icon_hint")}</div>
          </div>
        </div>
        <label className="d-flex flex-column gap-1">
          <span>{t("icon_emoji")}</span>
          <input
            type="text"
            className="c-input"
            value={emoji}
            maxLength={16}
            placeholder="😀"
            onInput={e => onEmojiInput((e.target as HTMLInputElement).value)}
          />
        </label>
        <label className="d-flex flex-column gap-1">
          <span>{t("icon_upload")}</span>
          <input type="file" accept="image/*" className="c-input" onChange={onFileChange} />
        </label>
        <div className="d-flex gap-2 mt-2">
          <button
            type="button"
            className="c-button is-link"
            onClick={() => {
              setEmoji("");
              setPreview(null);
            }}>
            {t("icon_auto")}
          </button>
          <div className="flex-grow-1" />
          <button type="button" className="c-button" onClick={onClose}>
            {t("cancel")}
          </button>
          <button type="button" className="c-button" disabled={saving} onClick={save}>
            {saving ? <span className="c-spinner" /> : t("save")}
          </button>
        </div>
      </div>
    </Modal>
  );
}
