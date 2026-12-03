-- +goose Up
-- Based on Mattermost Users, Sessions, Teams, TeamMembers, Channels and
-- ChannelMembers. Teams are called workspaces here; timestamps are UTC.

CREATE TABLE users (
    id varchar(26) PRIMARY KEY,
    username varchar(64) NOT NULL,
    email varchar(128) NOT NULL,
    password_hash text NOT NULL,
    display_name varchar(64) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE UNIQUE INDEX users_username_key ON users (lower(username));
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

CREATE TABLE sessions (
    id varchar(26) PRIMARY KEY,
    token_hash char(64) NOT NULL UNIQUE,
    user_id varchar(26) NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    last_activity_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    device_id varchar(128) NOT NULL DEFAULT '',
    CHECK (expires_at > created_at)
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

CREATE TABLE workspaces (
    id varchar(26) PRIMARY KEY,
    name varchar(64) NOT NULL UNIQUE,
    display_name varchar(64) NOT NULL,
    description varchar(255) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE workspace_members (
    workspace_id varchar(26) NOT NULL REFERENCES workspaces (id),
    user_id varchar(26) NOT NULL REFERENCES users (id),
    role varchar(16) NOT NULL DEFAULT 'member' CHECK (role IN ('member', 'admin')),
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    PRIMARY KEY (workspace_id, user_id)
);

CREATE INDEX workspace_members_user_id_idx ON workspace_members (user_id);

CREATE TABLE channels (
    id varchar(26) PRIMARY KEY,
    workspace_id varchar(26) NOT NULL REFERENCES workspaces (id),
    name varchar(64) NOT NULL,
    display_name varchar(64) NOT NULL,
    type char(1) NOT NULL DEFAULT 'O' CHECK (type IN ('O', 'P')),
    header varchar(1024) NOT NULL DEFAULT '',
    purpose varchar(250) NOT NULL DEFAULT '',
    creator_id varchar(26) NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    last_post_at timestamptz,
    event_seq bigint NOT NULL DEFAULT 0 CHECK (event_seq >= 0),
    UNIQUE (workspace_id, name)
);

CREATE INDEX channels_workspace_id_idx ON channels (workspace_id);

CREATE TABLE channel_members (
    channel_id varchar(26) NOT NULL REFERENCES channels (id),
    user_id varchar(26) NOT NULL REFERENCES users (id),
    role varchar(16) NOT NULL DEFAULT 'member' CHECK (role IN ('member', 'owner')),
    last_viewed_at timestamptz,
    msg_count bigint NOT NULL DEFAULT 0 CHECK (msg_count >= 0),
    mention_count bigint NOT NULL DEFAULT 0 CHECK (mention_count >= 0),
    last_update_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (channel_id, user_id)
);

CREATE INDEX channel_members_user_id_idx ON channel_members (user_id);

-- +goose Down
DROP TABLE channel_members;
DROP TABLE channels;
DROP TABLE workspace_members;
DROP TABLE workspaces;
DROP TABLE sessions;
DROP TABLE users;
