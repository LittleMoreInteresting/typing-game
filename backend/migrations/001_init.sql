-- TypeMaster Database Schema
-- PostgreSQL

-- Enable UUID extension (optional, for future use)
-- CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- Texts table
CREATE TABLE IF NOT EXISTS texts (
    id BIGSERIAL PRIMARY KEY,
    content TEXT NOT NULL,
    difficulty VARCHAR(20) NOT NULL,
    tags TEXT[] DEFAULT '{}',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_texts_difficulty ON texts(difficulty);
CREATE INDEX IF NOT EXISTS idx_texts_is_active ON texts(is_active);

-- Scores table
CREATE TABLE IF NOT EXISTS scores (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text_id BIGINT NOT NULL REFERENCES texts(id) ON DELETE CASCADE,
    wpm INTEGER NOT NULL,
    accuracy NUMERIC(5,2) NOT NULL,
    duration_ms INTEGER NOT NULL,
    error_count INTEGER NOT NULL,
    char_count INTEGER NOT NULL,
    correct_count INTEGER NOT NULL,
    difficulty VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_scores_user_id ON scores(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_scores_wpm ON scores(wpm DESC);
CREATE INDEX IF NOT EXISTS idx_scores_difficulty ON scores(difficulty);
-- Supports the leaderboard query (best score per user within a difficulty).
CREATE INDEX IF NOT EXISTS idx_scores_difficulty_user_wpm ON scores(difficulty, user_id, wpm DESC);

-- Insert default admin user (password: admin123 - bcrypt hash)
INSERT INTO users (username, email, password_hash, role) VALUES
('admin', 'admin@typemaster.local', '$2a$10$N9qo8uLOickgx2ZMRZoMy.MrqK3VxvBqX9JyqfGvI7p0mfkB5uML2', 'admin')
ON CONFLICT (username) DO NOTHING;

-- Insert seed texts (idempotent: skipped entirely when any text exists)
INSERT INTO texts (content, difficulty, tags)
SELECT * FROM (VALUES
-- Easy texts (10)
('The quick brown fox jumps over the lazy dog.', 'easy', ARRAY['classic', 'short']),
('Hello world, this is a simple typing test.', 'easy', ARRAY['greeting', 'basic']),
('Practice makes perfect when learning to type.', 'easy', ARRAY['motivation', 'basic']),
('A journey of a thousand miles begins with a single step.', 'easy', ARRAY['quote', 'wisdom']),
('Time flies when you are having fun typing.', 'easy', ARRAY['idiom', 'fun']),
('The sun rises in the east and sets in the west.', 'easy', ARRAY['nature', 'basic']),
('Knowledge is power, but practice is everything.', 'easy', ARRAY['quote', 'wisdom']),
('Good things come to those who wait patiently.', 'easy', ARRAY['idiom', 'patience']),
('Every cloud has a silver lining if you look closely.', 'easy', ARRAY['idiom', 'positive']),
('Actions speak louder than words in everything.', 'easy', ARRAY['idiom', 'classic']),

-- Medium texts (10)
('The art of typing efficiently involves maintaining proper finger placement on the home row, keeping your eyes on the screen, and practicing regularly to build muscle memory over time.', 'medium', ARRAY['technique', 'guide']),
('In the world of software development, typing speed can significantly impact productivity. Developers who type quickly can transcribe their thoughts into code with minimal friction, allowing ideas to flow naturally.', 'medium', ARRAY['programming', 'productivity']),
('The history of the keyboard dates back to the invention of the typewriter in the nineteenth century. The QWERTY layout was designed to prevent jamming of mechanical arms.', 'medium', ARRAY['history', 'keyboard']),
('Learning to touch type is a skill that will serve you throughout your entire career. It reduces mental overhead and allows you to focus on what you are writing rather than how you are writing it.', 'medium', ARRAY['skill', 'career']),
('The Olympic motto of faster, higher, stronger applies equally to typing. Competitions around the world bring together typists who can achieve speeds exceeding two hundred words per minute.', 'medium', ARRAY['competition', 'speed']),
('Programming languages require precise syntax and careful attention to detail. A single misplaced character can change the meaning of an entire function, making accuracy just as important as speed.', 'medium', ARRAY['programming', 'accuracy']),
('The cognitive benefits of typing practice extend beyond the keyboard. Studies suggest that the mental processes involved in typing can improve memory, focus, and overall cognitive function.', 'medium', ARRAY['science', 'health']),
('Digital communication has transformed how we interact. From emails to instant messages, the ability to type quickly and accurately has become an essential life skill in the modern world.', 'medium', ARRAY['communication', 'modern']),
('Ergonomics play a crucial role in typing comfort. Your chair height, monitor position, and keyboard placement all contribute to preventing repetitive strain injuries during extended sessions.', 'medium', ARRAY['health', 'ergonomics']),
('The concept of muscle memory is fundamental to touch typing. When you practice consistently, your fingers learn to find keys without conscious thought, freeing your mind for higher-level tasks.', 'medium', ARRAY['science', 'practice']),

-- Hard texts (10)
('In 1969, ARPANET transmitted its first message: "LO" — the system crashed before "LOGIN" could be completed. This humble beginning marked the dawn of the Internet, which would revolutionize communication, commerce, and culture across the globe in ways its creators could scarcely have imagined.', 'hard', ARRAY['history', 'internet', 'technology']),
('The debate between dynamically typed and statically typed programming languages has persisted for decades. Python, Ruby, and JavaScript favor flexibility and rapid prototyping, whereas Java, C++, and Go prioritize compile-time safety and performance optimization. Each paradigm offers distinct advantages depending on the problem domain.', 'hard', ARRAY['programming', 'debate', 'technical']),
('Quantum entanglement, described by Einstein as "spooky action at a distance," occurs when pairs of particles interact in ways that their quantum states remain correlated regardless of the distance separating them. This phenomenon forms the backbone of emerging quantum computing technologies.', 'hard', ARRAY['science', 'physics', 'quantum']),
('The Byzantine Generals Problem, formulated by Leslie Lamport in 1982, explores how distributed systems can achieve consensus when some participants may be malicious. This theoretical framework underpins modern blockchain consensus algorithms, including Proof-of-Work and Proof-of-Stake mechanisms.', 'hard', ARRAY['cryptography', 'blockchain', 'distributed-systems']),
('HTTP/3, standardized in RFC 9114 in June 2022, replaces TCP with QUIC — a UDP-based transport protocol that eliminates head-of-line blocking and reduces connection establishment latency through zero-round-trip time (0-RTT) resumption. Major browsers adopted it within months of publication.', 'hard', ARRAY['networking', 'protocol', 'web']),
('The CAP theorem, conjectured by Eric Brewer in 2000 and proved by Gilbert and Lynch in 2002, states that distributed data stores can provide at most two of three guarantees: Consistency, Availability, and Partition tolerance. This fundamental result shapes how engineers design everything from databases to microservices.', 'hard', ARRAY['distributed-systems', 'database', 'theory']),
('In linguistics, the Sapir-Whorf hypothesis suggests that language shapes thought. The strong version (linguistic determinism) claims language determines thought entirely, while the weak version (linguistic relativity) proposes it merely influences cognition. Empirical evidence remains mixed.', 'hard', ARRAY['linguistics', 'cognitive-science', 'theory']),
('The Tseytlin (or Tseytlin-Euler) solution to the Einstein field equations in string theory describes the dilaton and antisymmetric tensor backgrounds. It generalizes the Schwarzschild metric to the string frame, incorporating the graviton, dilaton, and Kalb-Ramond field into a unified geometric framework.', 'hard', ARRAY['physics', 'string-theory', 'mathematics']),
('Kubernetes, originating from Google internal projects Borg and Omega, has become the de facto container orchestration standard since its 1.0 release in 2015. It manages containerized workloads across clusters of machines, providing declarative configuration, automated scaling, self-healing, and rolling updates.', 'hard', ARRAY['devops', 'kubernetes', 'infrastructure']),
('The Fast Fourier Transform (FFT), popularized by Cooley and Tukey in 1965, reduces the complexity of computing the Discrete Fourier Transform from O(n^2) to O(n log n). This algorithmic breakthrough has enabled countless applications, from digital signal processing to image compression and computational physics.', 'hard', ARRAY['mathematics', 'algorithm', 'signal-processing'])
) AS seed(content, difficulty, tags)
WHERE NOT EXISTS (SELECT 1 FROM texts);
