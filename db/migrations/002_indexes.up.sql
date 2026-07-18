CREATE INDEX idx_messages_conversation ON messages(conversation_id, created_at DESC);

CREATE INDEX idx_participants_user ON participants(user_id);

CREATE INDEX idx_messages_sender ON messages(sender_id);

CREATE INDEX idx_users_username ON users(username);

CREATE INDEX idx_users_email ON users(email);
