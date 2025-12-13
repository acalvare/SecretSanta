import { useState, useEffect } from 'react';
import axios from 'axios';
import { useParams, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

function JoinEvent() {
    const { code } = useParams();
    const { user, login } = useAuth();
    const [event, setEvent] = useState(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const navigate = useNavigate();

    useEffect(() => {
        axios.get(`/api/invites/${code}`)
            .then(res => setEvent(res.data))
            .catch(err => {
                console.error(err);
                setError('Invalid invite link');
            })
            .finally(() => setLoading(false));
    }, [code]);

    const handleJoin = async () => {
        try {
            await axios.post('/api/events/join', { join_code: code });
            navigate(`/events/${event.id}`);
        } catch (err) {
            alert('Failed to join event');
        }
    };

    if (loading) return <div className="container">Checking invite...</div>;
    if (error) return <div className="container">{error}</div>;

    return (
        <div className="auth-page">
            <div className="card" style={{ maxWidth: '500px', width: '100%' }}>
                <h2>You're invited to</h2>
                <h1 style={{ color: 'var(--primary-color)', fontSize: '2.5rem', margin: '1rem 0' }}>{event.name}</h1>
                <p>Created by the organizer.</p>

                <div style={{ marginTop: '2rem' }}>
                    {!user ? (
                        <div style={{ textAlign: 'center' }}>
                            <p style={{ marginBottom: '1rem' }}>You need to sign in to join.</p>
                            <button onClick={() => login(window.location.pathname)}>Login with Google</button>
                        </div>
                    ) : (
                        <div style={{ textAlign: 'center' }}>
                            <p style={{ marginBottom: '1rem' }}>Join as <strong>{user.name}</strong>?</p>
                            <button onClick={handleJoin} style={{ width: '100%' }}>Join Event</button>
                        </div>
                    )}
                </div>
            </div>
        </div>
    );
}

export default JoinEvent;
