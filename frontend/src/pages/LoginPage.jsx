import { useEffect, useState } from 'react';
import { useAuth } from '../context/AuthContext';
import axios from 'axios';

function LoginPage() {
    const { login } = useAuth();
    const [devUsers, setDevUsers] = useState([]);

    useEffect(() => {
        // Check for dev mode users
        axios.get('/auth/dev/users')
            .then(res => setDevUsers(res.data))
            .catch(() => { /* Not in dev mode */ });
    }, []);

    const handleDevLogin = async (id) => {
        try {
            await axios.post(`/auth/dev/login/${id}`);
            window.location.href = '/dashboard';
        } catch (err) {
            alert('Dev login failed');
        }
    };

    return (
        <div className="auth-page">
            <div className="login-card">
                <h1>🎅 Secret Santa</h1>
                <p>Organize your holiday gift exchange with ease.</p>
                <button
                    onClick={() => login()}
                    className="login-btn"
                >
                    Sign in with Google
                </button>

                {devUsers.length > 0 && (
                    <div style={{ marginTop: '2rem', borderTop: '1px solid #444', paddingTop: '1rem' }}>
                        <h3>Dev Mode Login</h3>
                        <div style={{ display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
                            {devUsers.map(u => (
                                <button
                                    key={u.id}
                                    onClick={() => handleDevLogin(u.id)}
                                    style={{
                                        background: '#333',
                                        padding: '0.5rem',
                                        border: '1px solid #555',
                                        cursor: 'pointer',
                                        display: 'flex', alignItems: 'center', gap: '10px'
                                    }}
                                >
                                    <img src={u.avatar_url} style={{ width: '24px', borderRadius: '50%' }} />
                                    {u.name}
                                </button>
                            ))}
                        </div>
                    </div>
                )}
            </div>
        </div>
    );
}

export default LoginPage;
