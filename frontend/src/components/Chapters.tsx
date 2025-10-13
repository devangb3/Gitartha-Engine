
import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  Box,
  Card,
  CardContent,
  Typography,
  CircularProgress,
  Alert,
} from '@mui/material';

interface Chapter {
  id: number;
  name_en: string;
  name_hi?: string;
  summary_en?: string;
  summary_hi?: string;
  verse_count: number;
}

const Chapters = () => {
  const [chapters, setChapters] = useState<Chapter[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchChapters = async () => {
      try {
        const response = await fetch('/api/v1/chapters');
        if (!response.ok) {
          throw new Error(`Failed to fetch chapters: ${response.status} ${response.statusText}`);
        }
        const data = await response.json();
        console.log('Fetched chapters data:', data);
        
        // Handle the response structure: {chapters: Array}
        if (data && data.chapters && Array.isArray(data.chapters)) {
          setChapters(data.chapters);
        } else if (Array.isArray(data)) {
          // Fallback: if data is directly an array
          setChapters(data);
        } else {
          console.error('API response is not in expected format:', data);
          setError('Invalid data format received from server');
        }
      } catch (error) {
        console.error('Error fetching chapters:', error);
        setError((error as Error).message);
        // Ensure chapters remains an empty array on error
        setChapters([]);
      } finally {
        setLoading(false);
      }
    };

    fetchChapters();
  }, []);

  if (loading) {
    return <CircularProgress />;
  }

  if (error) {
    return <Alert severity="error">{error}</Alert>;
  }

  return (
    <Box sx={{ 
      display: 'grid', 
      gridTemplateColumns: 'repeat(auto-fill, minmax(300px, 1fr))', 
      gap: 2, 
      mt: 4 
    }}>
      {Array.isArray(chapters) && chapters.length > 0 ? (
        chapters.map((chapter) => (
          <Card
            key={chapter.id}
            component={Link}
            to={`/chapters/${chapter.id}`}
            sx={{ textDecoration: 'none', '&:hover': { boxShadow: 6 } }}
          >
            <CardContent>
              <Typography variant="h5">{`${chapter.id}. ${chapter.name_en}`}</Typography>
              {chapter.name_hi && (
                <Typography variant="h6" color="text.secondary">
                  {chapter.name_hi}
                </Typography>
              )}
              <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
                {chapter.verse_count} verses
              </Typography>
              {chapter.summary_en && (
                <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
                  {chapter.summary_en}
                </Typography>
              )}
            </CardContent>
          </Card>
        ))
      ) : (
        <Typography variant="body1" color="text.secondary">
          No chapters available. Make sure the backend server is running.
        </Typography>
      )}
    </Box>
  );
};

export default Chapters;

