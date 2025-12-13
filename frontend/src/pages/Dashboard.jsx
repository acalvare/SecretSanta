import { useState, useEffect } from 'react';
import axios from 'axios';
import { Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { loadGoogleMaps } from '../utils/googleMapsLoader';

function Dashboard() {
    const { user } = useAuth();
    const [events, setEvents] = useState([]);
    const [loading, setLoading] = useState(true);
    const [addressWarning, setAddressWarning] = useState(false);

    useEffect(() => {
        axios.get('/api/events')
            .then(res => setEvents(res.data || []))
            .catch(err => console.error(err))
            .finally(() => setLoading(false));
    }, []);

    // Check Address Validity
    useEffect(() => {
        if (!user?.address) return;

        // Simple check: Attempt to geocode.
        // Optimization: Could store "address_verified" in local storage to avoid repeated API calls.
        const cached = sessionStorage.getItem('address_verified');
        if (cached === user.address) return;

        loadGoogleMaps().then(maps => {
            const geocoder = new maps.Geocoder();
            geocoder.geocode({ address: user.address }, (results, status) => {
                if (status !== 'OK' || !results[0]) {
                    setAddressWarning(true);
                } else {
                    setAddressWarning(false);
                    sessionStorage.setItem('address_verified', user.address);
                }
            });
        }).catch(err => console.error(err));
    }, [user]);

    if (loading) return <div className="container">Loading events...</div>;

    return (
        <div className="container">
            {addressWarning && (
                <div style={{
                    backgroundColor: '#fee2e2',
                    color: '#991b1b',
                    padding: '1rem',
                    borderRadius: '8px',
                    marginBottom: '2rem',
                    border: '1px solid #f87171',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between'
                }}>
                    <span><strong>⚠️ Action Needed:</strong> We couldn't verify your address on Google Maps. Please update it to ensure gift delivery.</span>
                    <Link to="/register" style={{ fontWeight: 'bold', color: '#7f1d1d', textDecoration: 'underline' }}>Update Address</Link>
                </div>
            )}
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
                                display: 'block',
                                height: '100%',
                                transition: 'transform 0.2s'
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
