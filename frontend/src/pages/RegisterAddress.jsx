import { useState } from 'react';
import axios from 'axios';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

function RegisterAddress() {
    const [address, setAddress] = useState('');
    const [error, setError] = useState('');
    const navigate = useNavigate();
    const { setUser, user } = useAuth(); // We might need to refresh user logic

    const handleSubmit = async (e) => {
        e.preventDefault();
        try {
            await axios.post('/api/user/address', { address });
            // Update local user state immediately for better UX
            setUser({ ...user, address });
            navigate('/dashboard');
        } catch (err) {
            setError('Failed to update address');
        }
    };

    return (
        <div className="container">
            <div className="card">
                <h1>Welcome!</h1>
                <p>Please enter your address to continue. This will be shared with your Secret Santa.</p>
                {error && <p style={{ color: 'red' }}>{error}</p>}
                <form onSubmit={handleSubmit}>
                    <textarea
                        value={address}
                        onChange={(e) => setAddress(e.target.value)}
                        placeholder="123 Santa Lane, North Pole..."
                        rows="4"
                        required
                    />
                    <button type="submit">Save Address</button>
                </form>
            </div>
        </div>
    );
}

export default RegisterAddress;
