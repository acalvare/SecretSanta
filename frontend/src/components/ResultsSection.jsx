import { useState, useEffect } from 'react';
import axios from 'axios';

function ResultsSection({ eventId }) {
    const [results, setResults] = useState(null);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        axios.get(`/api/events/${eventId}/results`)
            .then(res => setResults(res.data))
            .catch(err => console.error(err))
            .finally(() => setLoading(false));
    }, [eventId]);

    if (loading) return <div>Loading results...</div>;
    if (!results) return <div>No results found.</div>;

    const { best_present_winner: presentWinner, best_guesser: guesserWinner } = results;

    return (
        <div style={{ marginTop: '2rem', padding: '2rem', background: '#312e81', borderRadius: '12px', textAlign: 'center' }}>
            <h1>🎉 Event Completed!</h1>
            <p>Here are the winners:</p>

            <div className="grid">
                <div className="card" style={{ background: 'gold', color: 'black' }}>
                    <h2>🎁 Best Present</h2>
                    {presentWinner ? (
                        <>
                            <h3>{presentWinner.name}</h3>
                            <p>{presentWinner.votes} votes</p>
                        </>
                    ) : (
                        <p>No votes cast.</p>
                    )}
                </div>

                <div className="card" style={{ background: 'silver', color: 'black' }}>
                    <h2>🕵️ Best Guesser</h2>
                    {guesserWinner ? (
                        <>
                            <h3>{guesserWinner.name}</h3>
                            <p>{guesserWinner.correct_guesses} correct guesses</p>
                        </>
                    ) : (
                        <p>No guesses made.</p>
                    )}
                </div>
            </div>
        </div>
    );
}

export default ResultsSection;
