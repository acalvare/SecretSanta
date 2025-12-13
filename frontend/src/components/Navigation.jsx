import { Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

function Navigation() {
    const { user, logout } = useAuth();

    if (!user) return null;

    return (
        <nav style={{
            background: 'var(--card-bg)', // Match card background or use a distinct color
            padding: '1rem 2rem',
            borderBottom: '1px solid rgba(255, 255, 255, 0.1)',
            marginBottom: '2rem',
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center'
        }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: '2rem' }}>
                <Link to="/dashboard" style={{
                    fontSize: '1.25rem',
                    fontWeight: 'bold',
                    textDecoration: 'none',
                    color: 'var(--text-primary)'
                }}>
                    🎅 Secret Santa
                </Link>
                <Link to="/dashboard" style={{
                    color: 'var(--text-secondary)',
                    textDecoration: 'none'
                }}>
                    Dashboard
                </Link>
            </div>

            <div style={{ display: 'flex', alignItems: 'center', gap: '1rem' }}>
                <span>{user.name}</span>
                <button
                    onClick={logout}
                    style={{
                        background: 'transparent',
                        border: '1px solid rgba(255,255,255,0.2)',
                        padding: '0.25rem 0.75rem',
                        fontSize: '0.9rem'
                    }}
                >
                    Logout
                </button>
            </div>
        </nav>
    );
}

export default Navigation;
