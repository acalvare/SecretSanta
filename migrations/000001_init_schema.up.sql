CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    google_id VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    address TEXT,
    avatar_url VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES users(id),
    name VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'DRAFT', -- DRAFT, REGISTRATION, MATCHED, VOTING, COMPLETED
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE memberships (
    event_id UUID NOT NULL REFERENCES events(id),
    user_id UUID NOT NULL REFERENCES users(id),
    status VARCHAR(50) NOT NULL DEFAULT 'INVITED', -- INVITED, JOINED, DECLINED
    target_user_id UUID REFERENCES users(id),
    gift_image_url VARCHAR(255),
    gift_video_url VARCHAR(255),
    gift_comment TEXT,
    PRIMARY KEY (event_id, user_id)
);

CREATE TABLE votes_present (
    event_id UUID NOT NULL REFERENCES events(id),
    voter_id UUID NOT NULL REFERENCES users(id),
    nominee_membership_user_id UUID NOT NULL REFERENCES users(id), -- The user who uploaded the gift
    PRIMARY KEY (event_id, voter_id)
);

CREATE TABLE votes_guess (
    event_id UUID NOT NULL REFERENCES events(id),
    guesser_id UUID NOT NULL REFERENCES users(id),
    subject_user_id UUID NOT NULL REFERENCES users(id), -- The recipient
    predicted_santa_id UUID NOT NULL REFERENCES users(id), -- Example: I guess that Bob (predicted) was Santa for Alice (subject)
    PRIMARY KEY (event_id, guesser_id, subject_user_id)
);
