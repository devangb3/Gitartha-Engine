
import { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import {
  Card,
  CardContent,
  Typography,
  CircularProgress,
  Alert,
  Button,
  Box,
} from '@mui/material';

interface Verse {
  id: string;
  chapter_id: number;
  verse_number: number;
  sanskrit: string;
  transliteration: string;
  english: string;
  hindi: string;
}

interface Chapter {
  id: number;
  name_en: string;
  name_hi?: string;
  summary_en?: string;
  summary_hi?: string;
  verse_count: number;
}

const Verse = () => {
  const { chapterNumber } = useParams<{ chapterNumber: string }>();
  const [chapter, setChapter] = useState<Chapter | null>(null);
  const [verses, setVerses] = useState<Verse[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchChapter = async () => {
      try {
        const response = await fetch(`/api/v1/chapters/${chapterNumber}`);
        if (!response.ok) {
          throw new Error(`Failed to fetch chapter: ${response.status} ${response.statusText}`);
        }
        const data = await response.json();
        console.log('Fetched chapter data:', data);
        
        // Handle the response structure: {chapter: Chapter, verses: Verse[]}
        if (data && data.chapter && data.verses && Array.isArray(data.verses)) {
          setChapter(data.chapter);
          setVerses(data.verses);
        } else {
          console.error('Invalid chapter data format:', data);
          setError('Invalid data format received from server');
        }
      } catch (error) {
        console.error('Error fetching chapter:', error);
        setError((error as Error).message);
      } finally {
        setLoading(false);
      }
    };

    if (chapterNumber) {
      fetchChapter();
    }
  }, [chapterNumber]);

  if (loading) {
    return <CircularProgress />;
  }

  if (error) {
    return <Alert severity="error">{error}</Alert>;
  }

  if (!chapter) {
    return <Alert severity="info">Chapter not found.</Alert>;
  }

  return (
    <Box sx={{ p: 1 }}>
      <Button component={Link} to="/" variant="outlined" sx={{ mb: 2 }}>
        Back to Chapters
      </Button>
      <Typography variant="h4" sx={{ mb: 2 }}>
        {chapter.name_en}
      </Typography>
      {chapter.name_hi && (
        <Typography variant="h5" color="text.secondary" sx={{ mb: 2 }}>
          {chapter.name_hi}
        </Typography>
      )}
      {chapter.summary_en && (
        <Typography variant="body1" color="text.secondary" sx={{ mb: 2 }}>
          {chapter.summary_en}
        </Typography>
      )}
      {Array.isArray(verses) && verses.map((verse) => (
        <Card key={verse.id} sx={{ mb: 2 }}>
          <CardContent>
            <Typography variant="h6">Verse {verse.verse_number}</Typography>
            <Typography variant="body1" sx={{ mt: 1, fontStyle: 'italic' }}>
              {verse.sanskrit}
            </Typography>
            <Typography variant="body1" sx={{ mt: 1 }}>
              {verse.transliteration}
            </Typography>
            <Typography variant="body1" sx={{ mt: 1 }}>
              {verse.english}
            </Typography>
            <Typography variant="body1" sx={{ mt: 1 }}>
              {verse.hindi}
            </Typography>
          </CardContent>
        </Card>
      ))}
    </Box>
  );
};

export default Verse;




