import { useEffect, useState } from "preact/hooks";
import { useI18n } from "../i18n";
import type { Lang, TranslationKey } from "../i18n";
import api from "../api";
import type { RefreshPlanResponse } from "../api-types";
import Modal from "./Modal";
import Icon, { IconName } from "./Icon";
import Tooltip from "./Tooltip";
import type { AppSettings, ItemViewMode, Layout, Theme } from "../models/settings";

const THEMES: Theme[] = ["light", "sepia", "night", "calino", "system"];

const LANGUAGES: { code: Lang; name: string }[] = [
  { code: "en", name: "English" },
  { code: "de", name: "Deutsch" },
  { code: "es", name: "Español" },
  { code: "fr", name: "Français" },
  { code: "ja", name: "日本語" },
  { code: "pt", name: "Português" },
  { code: "ru", name: "Русский" },
  { code: "zh", name: "简体中文" },
];

const LAYOUTS: { code: Layout; name: TranslationKey; icon: IconName }[] = [
  { code: "3column", name: "layout_3column", icon: "col3" },
  { code: "2column", name: "layout_2column", icon: "col2" },
];

const ITEM_VIEW_MODES: { code: ItemViewMode; name: TranslationKey }[] = [
  { code: "readable", name: "view_readable" },
  { code: "full", name: "view_full" },
];

function formatInterval(seconds: number): string {
  const total = Math.max(1, Math.round(seconds));
  const hours = Math.floor(total / 3600);
  const minutes = Math.round((total % 3600) / 60);
  if (hours > 0 && minutes > 0) return `${hours}h ${minutes}m`;
  if (hours > 0) return `${hours}h`;
  return `${minutes}m`;
}

function RetentionInput({
  value,
  onCommit,
}: {
  value: number;
  onCommit: (value: number) => void;
}) {
  const [text, setText] = useState(String(value));

  useEffect(() => {
    setText(String(value));
  }, [value]);

  const commit = () => {
    const next = Number.parseInt(text, 10);
    if (!Number.isFinite(next) || next < 1) {
      setText(String(value));
      return;
    }
    if (next !== value) onCommit(next);
  };

  return (
    <input
      type="number"
      min={1}
      className="c-input text-end"
      style={{ width: "80px" }}
      value={text}
      onInput={e => setText((e.target as HTMLInputElement).value)}
      onBlur={commit}
      onKeyDown={e => {
        e.stopPropagation();
        if (e.key === "Enter") (e.target as HTMLInputElement).blur();
      }}
    />
  );
}

interface DropdownAppProps {
  settings: AppSettings;
  onShowShortcuts: () => void;
  requiresAuth: boolean;
  onLogout: () => void;
}

export default function DropdownApp({
  settings,
  onShowShortcuts,
  requiresAuth,
  onLogout,
}: DropdownAppProps) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const [plan, setPlan] = useState<RefreshPlanResponse | null>(null);
  const [planLoading, setPlanLoading] = useState(false);

  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    setPlanLoading(true);
    api.feeds
      .refreshPlan()
      .then(data => {
        if (!cancelled) setPlan(data);
      })
      .catch(() => {
        if (!cancelled) setPlan(null);
      })
      .finally(() => {
        if (!cancelled) setPlanLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [open]);

  const sortedPlan = plan
    ? [...plan.feeds].sort(
        (a, b) =>
          a.interval_seconds - b.interval_seconds || a.title.localeCompare(b.title),
      )
    : [];

  return (
    <>
      <Tooltip label={t("settings_main")}>
        <button
          type="button"
          className="c-button-pill"
          aria-label={t("settings_main")}
          onClick={() => setOpen(true)}>
          <Icon name="anchor" />
        </button>
      </Tooltip>
      <Modal open={open} onHide={() => setOpen(false)} className="c-settings-dialog">
        <div className="p-3 p-md-4">
          <div className="d-flex align-items-center justify-content-between mb-3">
            <strong>{t("settings_main")}</strong>
            <button
              type="button"
              className="c-button-link outline-none p-1"
              aria-label={t("cancel")}
              style={{ lineHeight: 1 }}
              onClick={() => setOpen(false)}>
              <Icon name="x" />
            </button>
          </div>

          <div className="row g-4">
            <div className="col-12 col-md-6 d-flex flex-column gap-3">
              <div>
                <div className="c-dropdown-header mx-0 my-0 px-0 mb-1">{t("theme")}</div>
                <div className="row text-center m-0">
                  {THEMES.map(th => (
                    <Tooltip key={th} label={th} className="col px-0">
                      <button
                        type="button"
                        className={`c-button-link theme-swatch w-100 px-0 rounded-0 theme-${th}`}
                        aria-label={th}
                        aria-pressed={settings.values.theme_name.value === th}
                        onClick={() => settings.update({ theme_name: th })}
                      />
                    </Tooltip>
                  ))}
                </div>
              </div>

              <div>
                <div className="c-dropdown-header mx-0 my-0 px-0 mb-1">{t("layout")}</div>
                <div className="d-flex">
                  {LAYOUTS.map(layout => (
                    <Tooltip
                      key={layout.name}
                      label={t(layout.name)}
                      className="col-6 px-0 flex-fill theme-swatch">
                      <button
                        type="button"
                        className="c-dropdown-item flex-fill"
                        aria-label={layout.name}
                        aria-pressed={settings.values.layout.value === layout.code}
                        onClick={() => settings.update({ layout: layout.code })}>
                        <Icon className="me-1" name={layout.icon} />
                      </button>
                    </Tooltip>
                  ))}
                </div>
              </div>

              <div>
                <div className="c-dropdown-header mx-0 my-0 px-0 mb-1">{t("column3_view")}</div>
                <div className="d-flex">
                  {ITEM_VIEW_MODES.map(mode => (
                    <Tooltip key={mode.code} label={t(mode.name)} className="col px-0 flex-fill">
                      <button
                        type="button"
                        className="c-dropdown-item w-100 text-center"
                        aria-pressed={settings.values.item_view_mode.value === mode.code}
                        onClick={() => settings.update({ item_view_mode: mode.code })}>
                        {t(mode.name)}
                      </button>
                    </Tooltip>
                  ))}
                </div>
              </div>

              <div>
                <div className="c-dropdown-header mx-0 my-0 px-0 mb-1">{t("unread_view")}</div>
                <label className="d-flex align-items-center justify-content-between gap-2 py-1 cursor-pointer user-select-none">
                  <span>{t("hide_empty_feeds")}</span>
                  <input
                    type="checkbox"
                    checked={settings.values.unread_hide_empty.value}
                    onChange={e =>
                      settings.update({
                        unread_hide_empty: (e.target as HTMLInputElement).checked,
                      })
                    }
                    style={{ accentColor: "var(--v-active-bg)" }}
                  />
                </label>
              </div>

              <div>
                <div
                  className="c-dropdown-header mx-0 my-0 px-0 mb-1"
                  style={{ lineHeight: 1.2 }}>
                  <span lang="en">A</span> / <span lang="ja">あ</span> /{" "}
                  <span lang="zh">文</span>
                </div>
                <div className="row row-cols-8 text-center m-0">
                  {LANGUAGES.map(lang => (
                    <Tooltip key={lang.code} label={lang.name} className="col px-0">
                      <button
                        type="button"
                        className="c-dropdown-item text-center w-100"
                        aria-label={lang.name}
                        aria-pressed={settings.values.language.value === lang.code}
                        onClick={() => settings.update({ language: lang.code })}>
                        {lang.code}
                      </button>
                    </Tooltip>
                  ))}
                </div>
              </div>
            </div>

            <div className="col-12 col-md-6 d-flex flex-column gap-3">
              <div>
                <div className="c-dropdown-header mx-0 my-0 px-0 mb-1">{t("retention")}</div>
                <div className="d-flex align-items-center justify-content-between gap-2 py-1">
                  <span>{t("keep_items")}</span>
                  <RetentionInput
                    value={settings.values.items_keep_size.value}
                    onCommit={value => settings.update({ items_keep_size: value })}
                  />
                </div>
                <div className="d-flex align-items-center justify-content-between gap-2 py-1">
                  <span>{t("keep_days")}</span>
                  <RetentionInput
                    value={settings.values.items_keep_days.value}
                    onCommit={value => settings.update({ items_keep_days: value })}
                  />
                </div>
              </div>

              <div>
                <div className="c-dropdown-header mx-0 my-0 px-0 mb-1">
                  {t("refresh_schedule")}
                </div>
                <div className="small text-muted mb-1">
                  {t("refresh_schedule_hint", {
                    min: formatInterval(settings.values.refresh_rate.value * 60),
                  })}
                </div>
                {plan && !plan.auto_refresh && (
                  <div className="small text-muted mb-1">{t("auto_refresh_off")}</div>
                )}
                {planLoading ? (
                  <span className="c-spinner" />
                ) : plan ? (
                  <div
                    className="d-flex flex-column"
                    style={{ maxHeight: "16rem", overflowY: "auto" }}>
                    {sortedPlan.map(feed => (
                      <div
                        key={feed.feed_id}
                        className="d-flex align-items-center justify-content-between gap-2 py-1 border-bottom"
                        title={`${feed.weekly_items} items/week`}>
                        <span className="text-truncate">{feed.title}</span>
                        <span className="text-muted text-nowrap">
                          {formatInterval(feed.interval_seconds)}
                        </span>
                      </div>
                    ))}
                  </div>
                ) : (
                  <div className="small text-muted">{t("fail_load")}</div>
                )}
              </div>
            </div>
          </div>

          <div className="d-flex align-items-center justify-content-between gap-2 mt-3 pt-3 border-top">
            <button
              type="button"
              className="c-button-link d-flex align-items-center gap-1"
              onClick={() => {
                setOpen(false);
                onShowShortcuts();
              }}>
              <Icon name="help-circle" />
              {t("shortcuts")}
            </button>
            {requiresAuth && (
              <button
                type="button"
                className="c-button-link d-flex align-items-center gap-1"
                onClick={onLogout}>
                <Icon name="log-out" />
                {t("log_out")}
              </button>
            )}
          </div>
        </div>
      </Modal>
    </>
  );
}
