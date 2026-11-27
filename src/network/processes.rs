use std::collections::HashMap;
use std::fs;
use std::net::{IpAddr, Ipv4Addr, Ipv6Addr};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ConnectionInfo {
    pub pid: Option<u32>,
    pub process_name: String,
    pub protocol: String,
    pub local_addr: String,
    pub remote_addr: String,
    pub state: String,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ProcessSort {
    Pid,
    Name,
    Protocol,
    State,
}

impl ProcessSort {
    pub fn next(self) -> Self {
        match self {
            Self::Name => Self::Pid,
            Self::Pid => Self::Protocol,
            Self::Protocol => Self::State,
            Self::State => Self::Name,
        }
    }

    #[allow(dead_code)]
    pub fn prev(self) -> Self {
        match self {
            Self::Name => Self::State,
            Self::Pid => Self::Name,
            Self::Protocol => Self::Pid,
            Self::State => Self::Protocol,
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            Self::Pid => "PID",
            Self::Name => "Process",
            Self::Protocol => "Proto",
            Self::State => "State",
        }
    }
}

#[cfg(target_os = "linux")]
pub fn list_connections() -> Vec<ConnectionInfo> {
    let inode_map = build_inode_pid_map();
    let mut result = Vec::new();
    parse_proc_net("/proc/net/tcp", "TCP", false, &inode_map, &mut result);
    parse_proc_net("/proc/net/tcp6", "TCP6", true, &inode_map, &mut result);
    parse_proc_net("/proc/net/udp", "UDP", false, &inode_map, &mut result);
    parse_proc_net("/proc/net/udp6", "UDP6", true, &inode_map, &mut result);
    result
}

#[cfg(not(target_os = "linux"))]
pub fn list_connections() -> Vec<ConnectionInfo> {
    Vec::new()
}

fn build_inode_pid_map() -> HashMap<u64, (u32, String)> {
    let mut map = HashMap::new();
    let Ok(entries) = fs::read_dir("/proc") else {
        return map;
    };
    for entry in entries.flatten() {
        let fname = entry.file_name();
        let Some(pid_str) = fname.to_str() else {
            continue;
        };
        let Ok(pid) = pid_str.parse::<u32>() else {
            continue;
        };
        let fd_dir = entry.path().join("fd");
        let Ok(fds) = fs::read_dir(fd_dir) else {
            continue;
        };
        let comm = fs::read_to_string(entry.path().join("comm"))
            .map(|s| s.trim().to_string())
            .unwrap_or_else(|_| format!("pid:{pid}"));

        for fd in fds.flatten() {
            if let Ok(target) = fs::read_link(fd.path())
                && let Some(s) = target.to_str()
                && let Some(inner) = s.strip_prefix("socket:[").and_then(|x| x.strip_suffix(']'))
                && let Ok(inode) = inner.parse::<u64>()
            {
                map.insert(inode, (pid, comm.clone()));
            }
        }
    }
    map
}

fn parse_proc_net(
    path: &str,
    proto: &str,
    is_v6: bool,
    inode_map: &HashMap<u64, (u32, String)>,
    out: &mut Vec<ConnectionInfo>,
) {
    let Ok(content) = fs::read_to_string(path) else {
        return;
    };
    for line in content.lines().skip(1) {
        let cols: Vec<&str> = line.split_whitespace().collect();
        if cols.len() < 10 {
            continue;
        }
        let local_addr = parse_hex_addr(cols[1], is_v6);
        let remote_addr = parse_hex_addr(cols[2], is_v6);
        let state = tcp_state(cols[3]);
        let inode = cols[9].parse::<u64>().unwrap_or(0);
        let (pid, process_name) = inode_map
            .get(&inode)
            .map(|(p, n)| (Some(*p), n.clone()))
            .unwrap_or((None, "-".to_string()));

        out.push(ConnectionInfo {
            pid,
            process_name,
            protocol: proto.to_string(),
            local_addr,
            remote_addr,
            state: state.to_string(),
        });
    }
}

fn parse_hex_addr(raw: &str, is_v6: bool) -> String {
    let Some((ip_hex, port_hex)) = raw.split_once(':') else {
        return raw.to_string();
    };
    let port = u16::from_str_radix(port_hex, 16).unwrap_or(0);
    if !is_v6 && ip_hex.len() == 8 {
        if let Ok(v) = u32::from_str_radix(ip_hex, 16) {
            let ip = IpAddr::V4(Ipv4Addr::from(u32::from_be(v)));
            return format!("{ip}:{port}");
        }
    } else if is_v6 && ip_hex.len() == 32 {
        let mut bytes = [0u8; 16];
        for (i, chunk) in ip_hex.as_bytes().chunks(8).enumerate() {
            if let Ok(s) = std::str::from_utf8(chunk)
                && let Ok(word) = u32::from_str_radix(s, 16)
            {
                let be = word.to_le_bytes();
                bytes[i * 4..i * 4 + 4].copy_from_slice(&be);
            }
        }
        let ip = IpAddr::V6(Ipv6Addr::from(bytes));
        return format!("[{ip}]:{port}");
    }
    raw.to_string()
}

fn tcp_state(code: &str) -> &'static str {
    match code {
        "01" => "ESTABLISHED",
        "02" => "SYN_SENT",
        "03" => "SYN_RECV",
        "04" => "FIN_WAIT1",
        "05" => "FIN_WAIT2",
        "06" => "TIME_WAIT",
        "07" => "CLOSE",
        "08" => "CLOSE_WAIT",
        "09" => "LAST_ACK",
        "0A" => "LISTEN",
        "0B" => "CLOSING",
        _ => "UNKNOWN",
    }
}
