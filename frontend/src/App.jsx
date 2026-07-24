import React, { useState } from 'react';
import { Film, PlayCircle, Loader2 } from 'lucide-react';
import VideoPlayer from './VideoPlayer';

const BASE_URL = "http://127.0.0.1:8080/api";

export default function App() {
  const [videos, setVideos] = useState([]);
  const [selectedVideoUrl, setSelectedVideoUrl] = useState(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState(null);

  // Fetch videos from the backend API
  const fetchVideos = async () => {
    setIsLoading(true);
    setError(null);
    try {
      const response = await fetch(`${BASE_URL}/videos?limit=20&offset=0`);
      if (!response.ok) {
        throw new Error(`Server returned status: ${response.status}`);
      }
      const result = await response.json();
      
      // FIX: Extract array from response.data since your API wraps it in { "data": [...] }
      if (result && Array.isArray(result.data)) {
        setVideos(result.data);
      } else if (Array.isArray(result)) {
        setVideos(result);
      } else {
        setVideos([]);
      }
    } catch (err) {
      setError(err.message || "Failed to fetch videos from server.");
    } finally {
      setIsLoading(false);
    }
  };

  // Construct stream URL when a video item is clicked
  const handleSelectVideo = (video) => {
    let streamKey = video.object_key;

    if (streamKey) {
      // Replaces common video extensions (.mp4, .mkv, .mov, .avi, .webm) with .m3u8
      streamKey = streamKey.replace(/\.(mp4|mkv|mov|avi|webm)$/i, '.m3u8');
    }

    const videoUrl = `${BASE_URL}/video/${streamKey}`;
    setSelectedVideoUrl(videoUrl);
  };

  return (
    <div style={{ display: 'flex', height: '100vh', backgroundColor: '#0f172a', color: '#ffffff', fontFamily: 'sans-serif' }}>
      
      {/* --- SIDEBAR --- */}
      <aside style={{ width: '320px', backgroundColor: '#1e293b', borderRight: '1px solid #334155', display: 'flex', flexDirection: 'column' }}>
        
        {/* Sidebar Header with Icon Button */}
        <div style={{ padding: '16px', borderBottom: '1px solid #334155', display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'bold' }}>Dashboard</h2>
          
          {/* Action Icon Button to Fetch API */}
          <button
            onClick={fetchVideos}
            disabled={isLoading}
            style={{
              padding: '8px 12px',
              backgroundColor: '#4f46e5',
              color: '#ffffff',
              border: 'none',
              borderRadius: '6px',
              cursor: isLoading ? 'not-allowed' : 'pointer',
              display: 'flex',
              alignItems: 'center',
              gap: '8px'
            }}
            title="Get Videos List"
          >
            {isLoading ? <Loader2 size={18} className="animate-spin" /> : <Film size={18} />}
            <span>Get List</span>
          </button>
        </div>

        {/* Video List Items */}
        <div style={{ flex: 1, overflowY: 'auto', padding: '16px' }}>
          {error && (
            <div style={{ padding: '8px', backgroundColor: '#7f1d1d', color: '#fecaca', borderRadius: '4px', fontSize: '0.875rem', marginBottom: '12px' }}>
              {error}
            </div>
          )}

          {!isLoading && videos.length === 0 && !error && (
            <p style={{ color: '#94a3b8', fontSize: '0.875rem', textAlign: 'center', marginTop: '20px' }}>
              Click <strong>"Get List"</strong> to fetch videos.
            </p>
          )}

          {videos.map((video) => (
            <div
              key={video.id}
              onClick={() => handleSelectVideo(video)}
              style={{
                padding: '12px',
                borderRadius: '8px',
                backgroundColor: '#334155',
                marginBottom: '8px',
                cursor: 'pointer',
                display: 'flex',
                alignItems: 'center',
                gap: '12px',
                transition: 'background-color 0.2s'
              }}
            >
              <PlayCircle size={24} color="#818cf8" />
              <div style={{ overflow: 'hidden' }}>
                <div style={{ fontWeight: '600', fontSize: '0.875rem', textOverflow: 'ellipsis', overflow: 'hidden', whiteSpace: 'nowrap' }}>
                  {video.file_title || video.file_name}
                </div>
                <div style={{ fontSize: '0.75rem', color: '#94a3b8' }}>
                  {(video.file_size / (1024 * 1024)).toFixed(1)} MB
                </div>
              </div>
            </div>
          ))}
        </div>
      </aside>

      {/* --- MAIN VIDEO VIEW AREA --- */}
      <main style={{ flex: 1, display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', padding: '32px' }}>
        {selectedVideoUrl ? (
          <div style={{ width: '100%', maxWidth: '800px' }}>
            <h3 style={{ marginBottom: '12px', color: '#cbd5e1' }}>Playing Stream</h3>
            <VideoPlayer src={selectedVideoUrl} />
            <p style={{ fontSize: '0.8rem', color: '#64748b', marginTop: '8px', wordBreak: 'break-all' }}>
              Source: {selectedVideoUrl}
            </p>
          </div>
        ) : (
          <div style={{ textAlign: 'center', color: '#64748b' }}>
            <Film size={48} style={{ marginBottom: '12px' }} />
            <p style={{ fontSize: '1rem' }}>Select a video from the sidebar to stream</p>
          </div>
        )}
      </main>

    </div>
  );
}