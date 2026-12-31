use hbb_common::config;
use serde_json::{Map, Value};
use std::collections::HashMap;

// Chosen when the app is compiled. With neither set, this is an unmodified RustDesk build.
const EDITION: Option<&str> = option_env!("SARVDESK_EDITION");
const SERVER: Option<&str> = option_env!("SARVDESK_SERVER");

const PASSWORD_AND_CLICK: &str = "password-and-click";

fn edition_json(name: &str) -> Option<&'static str> {
    match name {
        "support" => Some(include_str!("../sarvdesk/editions/support.json")),
        "unattended" => Some(include_str!("../sarvdesk/editions/unattended.json")),
        "technician" => Some(include_str!("../sarvdesk/editions/technician.json")),
        _ => None,
    }
}

fn server_json(name: &str) -> Option<&'static str> {
    match name {
        "production" => Some(include_str!("../sarvdesk/servers/production.json")),
        "lab" => Some(include_str!("../sarvdesk/servers/lab.json")),
        _ => None,
    }
}

fn build_config(edition: &str, server: &str) -> Option<HashMap<String, Value>> {
    let mut data: HashMap<String, Value> = serde_json::from_str(edition_json(edition)?).ok()?;
    let server: Map<String, Value> = serde_json::from_str(server_json(server)?).ok()?;
    data.get_mut("override-settings")?
        .as_object_mut()?
        .extend(server);
    Some(data)
}

#[inline]
pub fn is_active() -> bool {
    EDITION.is_some()
}

pub fn apply() -> bool {
    let Some(edition) = EDITION else {
        return false;
    };
    let Some(data) = build_config(edition, SERVER.unwrap_or_default()) else {
        // Continuing would start an unlocked app that uses the public RustDesk servers.
        eprintln!("Invalid Sarvdesk build: edition {edition:?}, server {SERVER:?}");
        std::process::exit(1);
    };
    crate::common::apply_custom_client(data);
    true
}

pub fn password_and_click() -> bool {
    config::HARD_SETTINGS
        .read()
        .unwrap()
        .get(PASSWORD_AND_CLICK)
        .map_or(false, |v| v == "Y")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_edition_is_locked_to_its_server() {
        for (edition, server) in ["support", "unattended", "technician"]
            .iter()
            .flat_map(|e| ["production", "lab"].map(|s| (*e, s)))
        {
            let data = build_config(edition, server).unwrap();
            let settings = data["override-settings"].as_object().unwrap();
            for key in [
                "custom-rendezvous-server",
                "relay-server",
                "api-server",
                "key",
            ] {
                assert!(
                    !settings[key].as_str().unwrap().is_empty(),
                    "{edition}: {key}"
                );
            }
            assert_eq!(settings["direct-server"], "N");
            assert_eq!(settings["hide-server-settings"], "Y");
        }
        let production = &build_config("support", "production").unwrap()["override-settings"];
        assert_eq!(production["api-server"], "https://desk.sarvsepid.ir");
        // Everything by HTTPS, which also passes networks that drop what they do not know.
        assert_eq!(production["allow-websocket"], "Y");
        assert_eq!(
            build_config("support", "lab").unwrap()["conn-type"],
            "incoming"
        );
        let unattended = build_config("unattended", "lab").unwrap();
        assert_eq!(unattended["conn-type"], "incoming");
        assert!(!unattended.contains_key("disable-installation"));
        assert!(!unattended.contains_key("password"));
        assert_eq!(
            unattended["override-settings"]["verification-method"],
            "use-permanent-password"
        );
        assert_eq!(
            build_config("technician", "lab").unwrap()["conn-type"],
            "outgoing"
        );
    }

    #[test]
    fn unknown_names_are_refused() {
        assert!(build_config("typo", "lab").is_none());
        assert!(build_config("support", "").is_none());
    }
}
