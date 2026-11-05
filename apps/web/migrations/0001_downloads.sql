-- One row per completed download of a toa executable. No IP address or full
-- user agent is stored.
create table downloads (
	id       integer primary key autoincrement,
	at       text not null, -- UTC, ISO 8601
	file     text not null, -- windows-amd64, windows-arm64, linux-amd64, linux-arm64
	version  text not null, -- release on the site at the time, e.g. v1.9.0
	channel  text not null, -- browser, powershell or terminal (curl, wget)
	country  text,          -- two-letter code from Cloudflare
	referrer text           -- host of the linking page, if any
);

create index downloads_at on downloads (at);
