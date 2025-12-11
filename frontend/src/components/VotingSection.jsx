import { useState } from 'react';
import axios from 'axios';

function VotingSection({ event, user }) {
    const [votedNominee, setVotedNominee] = useState(null);
    const [guesses, setGuesses] = useState({}); // subjectID -> predictedID

    const handleVotePresent = async (nomineeID) => {
        try {
            await axios.post(`/api/events/${event.id}/vote`, { nominee_id: nomineeID });
            setVotedNominee(nomineeID);
            alert('Vote cast!');
        } catch (err) {
            alert('Failed to cast vote');
        }
    };

    const handleGuess = async (subjectID, predictedID) => {
        try {
            await axios.post(`/api/events/${event.id}/guess`, {
                subject_id: subjectID,
                predicted_id: predictedID
            });
            setGuesses({ ...guesses, [subjectID]: predictedID });
        } catch (err) {
            alert('Failed to submit guess');
        }
    };

    const membersWithGifts = event.members.filter(m => m.gift_image_url || m.gift_video_url);

    return (
        <div style={{ marginTop: '2rem' }}>
            <h2>🗳️ Voting Time!</h2>

            <div className="card" style={{ marginBottom: '2rem' }}>
                <h3>🏆 Best Present Vote</h3>
                <p>Which gift was the best one given?</p>
                <div style={{ display: 'flex', alignItems: 'center', gap: '1rem' }}>
                    <select
                        onChange={(e) => handleVotePresent(e.target.value)}
                        value={votedNominee || ''}
                        style={{ flex: 1 }}
                    >
                        <option value="">Select the best gift...</option>
                        {membersWithGifts.map(m => (
                            <option key={m.user.id} value={m.user.id}>
                                {m.gift_title || "Untitled Gift"} (Received by {m.user.name})
                            </option>
                        ))}
                    </select>
                </div>
                {votedNominee && <p style={{ marginTop: '0.5rem', color: 'var(--primary-color)' }}>✓ You voted!</p>}

                {/* Visual Gallery below logic if desired, or simplified */}
                <div className="grid" style={{ marginTop: '1rem' }}>
                    {membersWithGifts.map(m => (
                        <div key={m.user_id} className="card" style={{ padding: '0.5rem' }}>
                            <strong>{m.gift_title}</strong>
                            {m.gift_image_url && (
                                <img src={m.gift_image_url} alt="Gift" style={{ width: '100%', height: '150px', objectFit: 'cover', borderRadius: '4px' }} />
                            )}
                            <p style={{ fontSize: '0.8rem' }}>Received by {m.user.name}</p>
                        </div>
                    ))}
                </div>
            </div>

            <div className="card">
                <h3>🤔 Guess the Santa</h3>
                <p>For each person, guess who was their Secret Santa!</p>
                <div style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
                    {event.members.map(subject => (
                        <div key={subject.user_id} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0.5rem', borderBottom: '1px solid #333' }}>
                            <div style={{ display: 'flex', alignItems: 'center', gap: '1rem' }}>
                                <img src={subject.user.avatar_url} style={{ width: '32px', height: '32px', borderRadius: '50%' }} />
                                <span>Who was <strong>{subject.user.name}</strong>'s Santa?</span>
                            </div>
                            <select
                                onChange={(e) => handleGuess(subject.user.id, e.target.value)}
                                value={guesses[subject.user.id] || ''}
                                style={{ width: '200px', margin: 0 }}
                            >
                                <option value="">Select guess...</option>
                                {event.members
                                    .filter(m => m.user.id !== subject.user.id) // Can't be self-santa
                                    .map(candidate => (
                                        <option key={candidate.user.id} value={candidate.user.id}>
                                            {candidate.user.name}
                                        </option>
                                    ))}
                            </select>
                        </div>
                    ))}
                </div>
            </div>
        </div>
    );
}

export default VotingSection;
