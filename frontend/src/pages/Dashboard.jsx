import { useState, useEffect } from 'react';
import axios from 'axios';
import { Link } from 'react-router-dom';

function Dashboard() {
    const [events, setEvents] = useState([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        axios.get('/api/events')
            .then(res => setEvents(res.data || []))
            .catch(err => console.error(err))
            .finally(() => setLoading(false));
    }, []);

    if (loading) return <div className="container">Loading events...</div>;

    return (
        <div className="container">
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '2rem' }}>
                <h1>My Events</h1>
                <Link to="/events/new">
                    <button>+ Create New Event</button>
                </Link>
            </div>

            {events.length === 0 ? (
                <div className="card">
                    <p>You haven't joined any Secret Santa events yet.</p>
                </div>
            ) : (
                <div className="grid">
                    {events.map(event => (
                        <Link
                            key={event.id}
                            to={`/events/${event.id}`}
                            className="card"
                            style={{
                                textDecoration: 'none',
                                color: 'inherit',
                                display: 'block', // Ensure it behaves like a block card
                                height: '100%'
                            }}
                        >
                            <h3>{event.name}</h3>
                            <span className={`status-badge ${event.status.toLowerCase()}`}>
                                {event.status}
                            </span>
                            <p style={{ fontSize: '0.8rem', opacity: 0.7 }}>
                                Created on {new Date(event.created_at).toLocaleDateString()}
                            </p>
                        </Link>
                    ))}
                </div>
            )}
        </div>
    );
}

export default Dashboard;
