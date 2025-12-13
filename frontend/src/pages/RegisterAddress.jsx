import { useState, useEffect } from 'react';
import axios from 'axios';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

function RegisterAddress() {
    const { setUser, user } = useAuth();
    const [address, setAddress] = useState(user?.address || '');
    const [error, setError] = useState('');
    const navigate = useNavigate();

    // Initialize Autocomplete
    useEffect(() => {
        if (!window.google) return; // Wait for script

        const input = document.getElementById('address-input');
        if (input) {
            const autocomplete = new window.google.maps.places.Autocomplete(input, {
                types: ['address'],
            });

            autocomplete.addListener('place_changed', () => {
                const place = autocomplete.getPlace();
                if (place.formatted_address) {
                    setAddress(place.formatted_address);
                }
            });
        }
    }, []);

    const handleSubmit = async (e) => {
        e.preventDefault();
        try {
            await axios.post('/api/user/address', { address });
            setUser({ ...user, address });
            navigate('/dashboard');
        } catch (err) {
            setError('Failed to update address');
        }
    };

    return (
        <div className="container">
            <div className="card">
                <h1>{user?.address ? 'Update Address' : 'Welcome!'}</h1>
                <p>Please enter your address to continue. This will be shared with your Secret Santa.</p>
                {error && <p style={{ color: 'red' }}>{error}</p>}
                <form onSubmit={handleSubmit}>
                    <input
                        id="address-input"
                        type="text"
                        value={address}
                        onChange={(e) => setAddress(e.target.value)}
                        placeholder="Start typing your address..."
                        required
                        style={{ padding: '12px', width: '100%', marginBottom: '1rem' }}
                    />
                    <button type="submit">Save Address</button>
                </form>
            </div>
        </div>
    );
}

export default RegisterAddress;
