CREATE TABLE users (
  user_id UUID PRIMARY KEY,
  phone_number VARCHAR(20) UNIQUE NOT NULL,
  display_name VARCHAR(100) NOT NULL,
  about VARCHAR(160) DEFAULT 'Available',
  avatar_media_id UUID,
  identity_key BYTEA NOT NULL,
  vault_secret_hash TEXT,
  is_deleted BOOLEAN DEFAULT FALSE,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE user_devices (
  device_id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
  device_type VARCHAR(10) NOT NULL CHECK (device_type IN ('PRIMARY', 'LINKED')),
  platform VARCHAR(10) NOT NULL CHECK (platform IN ('IOS', 'ANDROID', 'WEB', 'DESKTOP')),
  identity_key BYTEA NOT NULL,
  signed_prekey BYTEA NOT NULL,
  fcm_token TEXT,
  apns_token TEXT,
  linked_at TIMESTAMPTZ DEFAULT NOW(),
  last_active TIMESTAMPTZ DEFAULT NOW(),
  is_active BOOLEAN DEFAULT TRUE
);

CREATE INDEX idx_user_devices_user_id ON user_devices(user_id);

CREATE TABLE chats (
  chat_id UUID PRIMARY KEY,
  chat_type VARCHAR(10) NOT NULL CHECK (chat_type IN ('direct', 'group', 'broadcast')),
  name VARCHAR(200),
  description TEXT,
  avatar_media_id UUID,
  created_by UUID REFERENCES users(user_id),
  max_members INT DEFAULT 1024,
  is_locked BOOLEAN DEFAULT FALSE,
  disappearing_timer INT DEFAULT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE chat_members (
  chat_id UUID NOT NULL REFERENCES chats(chat_id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
  role VARCHAR(20) DEFAULT 'member',
  joined_at TIMESTAMPTZ DEFAULT NOW(),
  muted_until TIMESTAMPTZ,
  PRIMARY KEY (chat_id, user_id)
);

CREATE TABLE media (
  media_id UUID PRIMARY KEY,
  uploader_id UUID REFERENCES users(user_id),
  media_type VARCHAR(20) NOT NULL,
  mime_type VARCHAR(50) NOT NULL,
  s3_key TEXT NOT NULL,
  s3_key_thumbnail TEXT,
  file_size_bytes BIGINT NOT NULL,
  width INT,
  height INT,
  duration_ms INT,
  waveform_data JSONB,
  blurhash VARCHAR(100),
  encrypted_key BYTEA NOT NULL,
  sha256_hash CHAR(64) NOT NULL,
  upload_confirmed BOOLEAN DEFAULT FALSE,
  uploaded_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE messages (
  message_id UUID PRIMARY KEY,
  chat_id UUID NOT NULL REFERENCES chats(chat_id) ON DELETE CASCADE,
  sender_id UUID NOT NULL REFERENCES users(user_id),
  message_type VARCHAR(20) NOT NULL,
  encrypted_body BYTEA,
  reply_to_id UUID REFERENCES messages(message_id),
  forwarded_from_id UUID REFERENCES messages(message_id),
  media_id UUID REFERENCES media(media_id),
  status SMALLINT DEFAULT 0,
  is_starred BOOLEAN DEFAULT FALSE,
  expires_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_messages_chat_pagination ON messages(chat_id, message_id DESC);
CREATE INDEX idx_messages_created_at ON messages(created_at);

CREATE TABLE message_reactions (
  message_id UUID NOT NULL REFERENCES messages(message_id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
  emoji VARCHAR(32) NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW(),
  PRIMARY KEY (message_id, user_id, emoji)
);

CREATE TABLE statuses (
  status_id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
  media_id UUID REFERENCES media(media_id),
  encrypted_caption BYTEA,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_statuses_user_expiry ON statuses(user_id, expires_at);

CREATE TABLE status_views (
  status_id UUID NOT NULL REFERENCES statuses(status_id) ON DELETE CASCADE,
  viewer_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
  viewed_at TIMESTAMPTZ DEFAULT NOW(),
  PRIMARY KEY (status_id, viewer_id)
);

CREATE TABLE one_time_prekeys (
  key_id BIGSERIAL PRIMARY KEY,
  device_id UUID NOT NULL REFERENCES user_devices(device_id) ON DELETE CASCADE,
  public_key BYTEA NOT NULL,
  consumed_at TIMESTAMPTZ
);

CREATE INDEX idx_one_time_prekeys_device_available ON one_time_prekeys(device_id) WHERE consumed_at IS NULL;
