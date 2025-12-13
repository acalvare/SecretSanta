import { useState, useEffect } from 'react';
import axios from 'axios';
import { useParams, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { loadGoogleMaps } from '../utils/googleMapsLoader';
import GiftUpload from '../components/GiftUpload';
import VotingSection from '../components/VotingSection';
import ResultsSection from '../components/ResultsSection';

function EventDetails() {
    const { id } = useParams();
    const { user } = useAuth();
    const [event, setEvent] = useState(null);
    const [loading, setLoading] = useState(true);

    const fetchEvent = () => {
        setLoading(true);
        axios.get(`/api/events/${id}`)
            .then(res => setEvent(res.data))
            .catch(err => console.error(err))
            .finally(() => setLoading(false));
    };

    useEffect(() => {
        fetchEvent();
    }, [id]);

    // Initialize Map when target is available
    useEffect(() => {
        if (!event || !user) return;

        const myMemberInfo = event.members && event.members.find(m => m.user_id === user.id);
        const target = myMemberInfo?.target_user;
        const address = target?.address;

        if (address) {
            loadGoogleMaps().then(maps => {
                const geocoder = new maps.Geocoder();
                geocoder.geocode({ address: address }, (results, status) => {
                    if (status === 'OK' && results[0]) {
                        const location = results[0].geometry.location;
                        const mapDiv = document.getElementById('target-map');
                        if (mapDiv) {
                            const map = new maps.Map(mapDiv, {
                                center: location,
                                zoom: 15,
                                disableDefaultUI: true,
                                zoomControl: true,
                            });
                            new maps.Marker({
                                position: location,
                                map: map,
                                title: target.name,
                                animation: maps.Animation.DROP,
                            });
                        }
                    } else {
                        console.warn('Geocode was not successful for the following reason: ' + status);
                        const mapDiv = document.getElementById('target-map');
                        if (mapDiv) {
                            mapDiv.innerHTML = '<div style="display:flex;align-items:center;justify-content:center;height:100%;color:#aaa;">Map unavailable for this address</div>';
                        }
                    }
                });
            }).catch(err => console.error(err));
        }
    }, [event, user]);

    if (loading) return <div className="container">Loading...</div>;
    if (!event) return <div className="container">Event not found</div>;

    const isOwner = event.owner_id === user.id;
    const myMemberInfo = event.members && event.members.find(m => m.user_id === user.id);
    const myTarget = myMemberInfo?.target_user;

    const copyInviteLink = () => {
        const link = `${window.location.origin}/invite/${event.join_code}`;
        navigator.clipboard.writeText(link);
        alert('Invite link copied!');
    };

    const updateStatus = async (status) => {
        // if (!confirm(`Are you sure you want to change status to ${status}?`)) return;
        try {
            await axios.post(`/api/events/${id}/status`, { status });
            fetchEvent();
        } catch (err) {
            alert('Failed to update status');
        }
    };

    return (
        <div className="container">
            <div className="card">
                <div className="event-header">
                    <div>
                        <h1>{event.name}</h1>
                        <span className="status-badge" style={{ background: 'var(--secondary-color)', padding: '4px 8px', borderRadius: '4px' }}>
                            {event.status}
                        </span>
                    </div>
                    <div className="event-actions">
                        {isOwner && event.status === 'DRAFT' && (
                            <button onClick={() => updateStatus('REGISTRATION')}>Open Registration</button>
                        )}
                        {isOwner && event.status === 'REGISTRATION' && (
                            <button onClick={() => updateStatus('MATCHED')}>Start Matching</button>
                        )}
                        {isOwner && event.status === 'MATCHED' && (
                            <button onClick={() => updateStatus('VOTING')}>Start Voting</button>
                        )}
                        {isOwner && event.status === 'VOTING' && (
                            <button onClick={() => updateStatus('COMPLETED')}>Finish Event</button>
                        )}
                    </div>
                </div>

                {event.status === 'REGISTRATION' && (
                    <div className="invite-box">
                        <h3>Invite Friends</h3>
                        <p>Share this link to let people join:</p>
                        <div className="invite-controls">
                            <input readOnly value={`${window.location.origin}/invite/${event.join_code}`} />
                            <button onClick={copyInviteLink}>Copy</button>
                        </div>
                    </div>
                )}

                {myTarget && event.status === 'MATCHED' && (
                    <div style={{ marginTop: '2rem', background: 'linear-gradient(45deg, #f43f5e, #e11d48)', padding: '1.5rem', borderRadius: '12px' }}>
                        <h2 style={{ marginTop: 0 }}>🎅 You are the Secret Santa for:</h2>
                        <div style={{ display: 'flex', alignItems: 'center', gap: '1rem', marginTop: '1rem' }}>
                            <img
                                src={myTarget.avatar_url}
                                alt={myTarget.name}
                                style={{ width: '64px', height: '64px', borderRadius: '50%', border: '2px solid white' }}
                            />
                            <div>
                                <h3 style={{ margin: 0 }}>{myTarget.name}</h3>
                                {myTarget.address && <p style={{ margin: '0.5rem 0', fontStyle: 'italic' }}>📍 {myTarget.address}</p>}
                            </div>
                        </div>

                        {/* Google Map Visualization */}
                        <div id="target-map" style={{ width: '100%', height: '300px', marginTop: '1rem', borderRadius: '8px', background: '#333' }}></div>

                        <script>
                            {/* Logic to init map is better inside useEffect */}
                        </script>

                        <GiftUpload
                            eventId={event.id}
                            onUploadSuccess={fetchEvent}
                            existingGift={myMemberInfo}
                        />
                    </div>
                )}

                {event.status === 'VOTING' && (
                    <VotingSection event={event} user={user} />
                )}

                {event.status === 'COMPLETED' && (
                    <ResultsSection eventId={event.id} />
                )}

                <div style={{ marginTop: '3rem' }}>
                    <h2>Participants ({event.members ? event.members.length : 0})</h2>
                    <div className="grid">
                        {event.members && event.members.map(m => (
                            <div key={m.user_id} className="card" style={{ padding: '1rem', display: 'flex', alignItems: 'center', gap: '1rem' }}>
                                <img src={m.user.avatar_url} style={{ width: '48px', height: '48px', borderRadius: '50%' }} />
                                <div>
                                    <strong>{m.user.name}</strong>
                                    <br />
                                    <small>{m.status}</small>
                                    {event.status !== 'DRAFT' && event.status !== 'REGISTRATION' && (
                                        <div style={{ marginTop: '0.25rem', fontSize: '0.85em' }}>
                                            {m.gift_image_url || m.gift_video_url ? (
                                                <span style={{ color: 'var(--success-color)' }}>🎁 Gift Uploaded</span>
                                            ) : (
                                                <span style={{ color: '#fbbf24' }}>⏳ Waiting</span>
                                            )}
                                        </div>
                                    )}
                                </div>
                            </div>
                        ))}
                    </div>
                </div>
            </div>
        </div>
    );
}

export default EventDetails;
