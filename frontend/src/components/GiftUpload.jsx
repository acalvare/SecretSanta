import { useState, useEffect } from 'react';
import axios from 'axios';

function GiftUpload({ eventId, onUploadSuccess, existingGift }) {
    // Initialize with existing data if available
    const [image, setImage] = useState(null); // File objects cannot be pre-filled securely
    const [video, setVideo] = useState(null);
    const [comment, setComment] = useState(existingGift?.gift_comment || '');
    const [title, setTitle] = useState(existingGift?.gift_title || '');
    const [uploading, setUploading] = useState(false);

    // Update state if existingGift changes (e.g. after refresh)
    useEffect(() => {
        if (existingGift) {
            setTitle(existingGift.gift_title || '');
            setComment(existingGift.gift_comment || '');
        }
    }, [existingGift]);

    const handleFileChange = (e, setter) => {
        setter(e.target.files[0]);
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
        // If editing, allow keeping existing title if not changed? Yes, state has it.
        // But if clearing title? Required field.
        if (!title) {
            alert('Please provide a title for your gift.');
            return;
        }

        setUploading(true);
        const formData = new FormData();
        if (image) formData.append('image', image);
        if (video) formData.append('video', video);
        formData.append('title', title);
        formData.append('comment', comment);

        try {
            await axios.post(`/api/events/${eventId}/gift`, formData, {
                headers: { 'Content-Type': 'multipart/form-data' }
            });
            alert('Gift updated successfully!');
            onUploadSuccess();
        } catch (err) {
            console.error(err);
            alert('Failed to upload gift');
        } finally {
            setUploading(false);
        }
    };

    const isEditing = !!existingGift?.gift_title;

    return (
        <div style={{ marginTop: '2rem', padding: '1rem', border: '1px solid var(--border-color)', borderRadius: '8px', background: 'var(--card-bg)' }}>
            <h3>{isEditing ? '✏️ Edit Your Gift' : '🎁 Upload Received Gift'}</h3>
            <p>
                {isEditing
                    ? 'Need to make changes? Update the details below. (Files will be overwritten only if you select new ones)'
                    : 'Share what you got! Gift Title is required, photo/video is optional.'}
            </p>
            <form onSubmit={handleSubmit}>
                <div style={{ marginBottom: '1rem' }}>
                    <label>Gift Title:</label><br />
                    <input
                        type="text"
                        value={title}
                        onChange={(e) => setTitle(e.target.value)}
                        placeholder="e.g. Handmade Wool Scarf"
                        required
                        style={{ width: '100%', padding: '0.5rem', marginTop: '0.25rem' }}
                    />
                </div>
                <div style={{ marginBottom: '1rem' }}>
                    <label>Image:</label><br />
                    <input type="file" accept="image/*" onChange={(e) => handleFileChange(e, setImage)} />
                </div>
                <div style={{ marginBottom: '1rem' }}>
                    <label>Video (optional):</label><br />
                    <input type="file" accept="video/*" onChange={(e) => handleFileChange(e, setVideo)} />
                </div>
                <div style={{ marginBottom: '1rem' }}>
                    <label>Message/Comment:</label><br />
                    <textarea value={comment} onChange={(e) => setComment(e.target.value)} rows="2" placeholder="Merry Christmas!" />
                </div>
                <button type="submit" disabled={uploading}>
                    {uploading ? 'Uploading...' : 'Submit Gift'}
                </button>
            </form>
        </div>
    );
}

export default GiftUpload;
