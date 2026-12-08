//! Integrates local application settings.
use std::{collections::BTreeMap, fs, path::PathBuf};

use serde::{Deserialize, Serialize};
use serde_json::Value;

use crate::{Error, Result};

const NO_PROXY_KEY: &str = "http.noProxy";
const KEYS: [&str; 5] = [
    "http.proxy",
    "http.proxyKerberosServicePrincipal",
    "http.proxySupport",
    "cursor.general.disableHttp2",
    "http.experimental.systemCertificatesV2",
];

fn path() -> Result<PathBuf> {
    let home = dirs::home_dir()
        .ok_or_else(|| Error::Config("cannot resolve user home directory".into()))?;
    match std::env::consts::OS {
        "macos" => Ok(home.join("Library/Application Support/Cursor/User/settings.json")),
        "windows" => Ok(std::env::var_os("APPDATA")
            .map(PathBuf::from)
            .unwrap_or_else(|| home.join("AppData/Roaming"))
            .join("Cursor/User/settings.json")),
        "linux" => Ok(std::env::var_os("XDG_CONFIG_HOME")
            .map(PathBuf::from)
            .unwrap_or_else(|| home.join(".config"))
            .join("Cursor/User/settings.json")),
        platform => Err(Error::Config(format!(
            "Cursor settings are unsupported on {platform}"
        ))),
    }
}

fn read() -> Result<BTreeMap<String, Value>> {
    let path = path()?;
    let data = match fs::read_to_string(path) {
        Ok(data) => data,
        Err(error) if error.kind() == std::io::ErrorKind::NotFound => return Ok(BTreeMap::new()),
        Err(error) => return Err(error.into()),
    };
    if data.trim().is_empty() {
        return Ok(BTreeMap::new());
    }
    json5::from_str(&data)
        .map_err(|error| Error::Config(format!("parse Cursor settings JSONC: {error}")))
}

fn write(settings: &BTreeMap<String, Value>) -> Result<()> {
    let path = path()?;
    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent)?;
    }
    let data = serde_json::to_vec_pretty(settings)?;
    let temp = path.with_extension("json.tmp");
    fs::write(&temp, [data.as_slice(), b"\n"].concat())?;
    fs::rename(temp, path)?;
    Ok(())
}

pub fn write_proxy_settings(proxy_url: &str) -> Result<()> {
    let mut settings = read()?;
    let backup_path = backup_path()?;
    let mut backup = match read_backup()? {
        Some(backup) => backup,
        None => ProxyBackup {
            proxy_url: proxy_url.to_owned(),
            previous: KEYS
                .iter()
                .copied()
                .chain([NO_PROXY_KEY])
                .map(|key| (key.to_owned(), settings.get(key).cloned()))
                .collect(),
        },
    };
    backup.proxy_url = proxy_url.to_owned();
    let temp = backup_path.with_extension("tmp");
    fs::write(&temp, serde_json::to_vec(&backup)?)?;
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        fs::set_permissions(&temp, fs::Permissions::from_mode(0o600))?;
    }
    fs::rename(temp, backup_path)?;
    settings.remove(NO_PROXY_KEY);
    settings.insert(KEYS[0].into(), Value::String(proxy_url.into()));
    settings.insert(KEYS[1].into(), Value::String(proxy_url.into()));
    settings.insert(KEYS[2].into(), Value::String("on".into()));
    settings.insert(KEYS[3].into(), Value::Bool(true));
    settings.insert(KEYS[4].into(), Value::Bool(true));
    write(&settings)
}

pub fn clear_proxy_settings() -> Result<()> {
    // Only the snapshot in AiHub's private directory proves ownership.
    // A proxy signature alone may belong to the original Cursor BYOK.
    let Some(backup) = read_backup()? else {
        return Ok(());
    };
    let mut settings = read()?;
    let before = settings.clone();
    restore_values(&mut settings, &backup);
    if settings != before {
        write(&settings)?;
    }
    fs::remove_file(backup_path()?)?;
    Ok(())
}

#[derive(Serialize, Deserialize)]
struct ProxyBackup {
    proxy_url: String,
    previous: BTreeMap<String, Option<Value>>,
}

fn backup_path() -> Result<PathBuf> {
    Ok(crate::config::managed_data_dir()?.join("cursor-proxy-backup.json"))
}

fn read_backup() -> Result<Option<ProxyBackup>> {
    match fs::read(backup_path()?) {
        Ok(data) => serde_json::from_slice(&data)
            .map(Some)
            .map_err(|error| Error::Config(format!("read AiHub Cursor proxy backup: {error}"))),
        Err(error) if error.kind() == std::io::ErrorKind::NotFound => Ok(None),
        Err(error) => Err(error.into()),
    }
}

fn managed_value(key: &str, proxy_url: &str) -> Option<Value> {
    match key {
        NO_PROXY_KEY => None,
        "http.proxy" | "http.proxyKerberosServicePrincipal" => {
            Some(Value::String(proxy_url.into()))
        }
        "http.proxySupport" => Some(Value::String("on".into())),
        _ => Some(Value::Bool(true)),
    }
}

fn restore_values(settings: &mut BTreeMap<String, Value>, backup: &ProxyBackup) {
    for key in KEYS.iter().copied().chain([NO_PROXY_KEY]) {
        // Preserve any setting edited independently after connecting.
        if settings.get(key) != managed_value(key, &backup.proxy_url).as_ref() {
            continue;
        }
        match backup.previous.get(key).cloned().flatten() {
            Some(value) => {
                settings.insert(key.to_owned(), value);
            }
            None => {
                settings.remove(key);
            }
        }
    }
}

pub fn settings_match(proxy_url: &str) -> Result<bool> {
    if !read_backup()?.is_some_and(|backup| backup.proxy_url == proxy_url) {
        return Ok(false);
    }
    let settings = read()?;
    Ok(
        settings.get(KEYS[0]) == Some(&Value::String(proxy_url.into()))
            && settings.get(KEYS[1]) == Some(&Value::String(proxy_url.into()))
            && settings.get(KEYS[2]) == Some(&Value::String("on".into()))
            && settings.get(KEYS[3]) == Some(&Value::Bool(true))
            && settings.get(KEYS[4]) == Some(&Value::Bool(true)),
    )
}

pub fn clear_stale_managed_settings() -> Result<()> {
    clear_proxy_settings()
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn aihub_restore_own_values_preserves_independent_edits() {
        let proxy = "http://127.0.0.1:3438";
        let backup = ProxyBackup {
            proxy_url: proxy.into(),
            previous: BTreeMap::from([
                (
                    "http.proxy".into(),
                    Some(Value::String("http://previous-proxy:8888".into())),
                ),
                (NO_PROXY_KEY.into(), Some(Value::String("localhost".into()))),
            ]),
        };
        let mut settings: BTreeMap<String, Value> = KEYS
            .iter()
            .copied()
            .map(|key| (key.into(), managed_value(key, proxy).unwrap()))
            .collect();
        settings.insert("cursor.general.disableHttp2".into(), Value::Bool(false));
        settings.insert("editor.fontSize".into(), Value::from(16));
        restore_values(&mut settings, &backup);
        assert_eq!(
            settings["http.proxy"],
            Value::String("http://previous-proxy:8888".into())
        );
        assert_eq!(settings[NO_PROXY_KEY], Value::String("localhost".into()));
        assert_eq!(settings["cursor.general.disableHttp2"], Value::Bool(false));
        assert_eq!(settings["editor.fontSize"], Value::from(16));
        assert!(!settings.contains_key("http.proxySupport"));
    }
}
