import React, { useState, useEffect } from 'react';

function App() {
  const [posts, setPosts] = useState([]);
  const [users, setUsers] = useState([]);
  const [newPost, setNewPost] = useState('');
  const [newUser, setNewUser] = useState({ username: '', email: '' });
  const [currentUserId, setCurrentUserId] = useState(1);

  useEffect(() => {
    fetchPosts();
    fetchUsers();
  }, []);

  const fetchPosts = async () => {
    const res = await fetch('/api/posts');
    const data = await res.json();
    setPosts(data);
  };

  const fetchUsers = async () => {
    const res = await fetch('/api/users');
    const data = await res.json();
    setUsers(data);
  };

  const createPost = async (e) => {
    e.preventDefault();
    await fetch('/api/posts', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ content: newPost, user_id: currentUserId })
    });
    setNewPost('');
    fetchPosts();
  };

  const createUser = async (e) => {
    e.preventDefault();
    await fetch('/api/users', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(newUser)
    });
    setNewUser({ username: '', email: '' });
    fetchUsers();
  };

  return (
    <div style={{ maxWidth: '600px', margin: '0 auto', padding: '20px', fontFamily: 'Arial, sans-serif' }}>
      <h1>Accio</h1>
      
      <div style={{ marginBottom: '30px' }}>
        <h2>Create Post</h2>
        <form onSubmit={createPost}>
          <textarea
            value={newPost}
            onChange={(e) => setNewPost(e.target.value)}
            placeholder="What's on your mind?"
            style={{ width: '100%', padding: '10px', marginBottom: '10px', minHeight: '80px' }}
          />
          <button type="submit" style={{ padding: '10px 20px', cursor: 'pointer' }}>Post</button>
        </form>
      </div>

      <div style={{ marginBottom: '30px' }}>
        <h2>Create User</h2>
        <form onSubmit={createUser}>
          <input
            type="text"
            value={newUser.username}
            onChange={(e) => setNewUser({ ...newUser, username: e.target.value })}
            placeholder="Username"
            style={{ width: '100%', padding: '10px', marginBottom: '10px' }}
          />
          <input
            type="email"
            value={newUser.email}
            onChange={(e) => setNewUser({ ...newUser, email: e.target.value })}
            placeholder="Email"
            style={{ width: '100%', padding: '10px', marginBottom: '10px' }}
          />
          <button type="submit" style={{ padding: '10px 20px', cursor: 'pointer' }}>Create User</button>
        </form>
      </div>

      <div>
        <h2>Posts</h2>
        {posts.map(post => (
          <div key={post.id} style={{ border: '1px solid #ddd', padding: '15px', marginBottom: '10px', borderRadius: '5px' }}>
            <p>{post.content}</p>
            <small style={{ color: '#666' }}>User ID: {post.user_id} | {new Date(post.created_at).toLocaleString()}</small>
          </div>
        ))}
      </div>

      <div style={{ marginTop: '30px' }}>
        <h2>Users</h2>
        {users.map(user => (
          <div key={user.id} style={{ border: '1px solid #ddd', padding: '15px', marginBottom: '10px', borderRadius: '5px' }}>
            <strong>{user.username}</strong>
            <p>{user.email}</p>
            <small style={{ color: '#666' }}>{new Date(user.created_at).toLocaleString()}</small>
          </div>
        ))}
      </div>
    </div>
  );
}

export default App;
