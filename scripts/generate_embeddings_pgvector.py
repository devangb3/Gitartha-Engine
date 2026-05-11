#!/usr/bin/env python3
"""
Generate embeddings for Bhagavad Gita verses and store them in PostgreSQL with pgvector.
Lightweight implementation without fallbacks.
"""
import os
import csv
import sys
from pathlib import Path
from dotenv import load_dotenv

try:
    import psycopg2
    from sentence_transformers import SentenceTransformer
    import numpy as np
except ImportError as e:
    print(f"Missing dependencies: {e}")
    print("Install with: pip install sentence-transformers psycopg2-binary")
    sys.exit(1)


def main():
    repo_root = Path(__file__).resolve().parents[1]
    csv_path = Path(os.getenv("BG_CSV_PATH", repo_root / "bg.csv"))
    
    if not csv_path.exists():
        print(f"Error: {csv_path} not found. Set BG_CSV_PATH or place bg.csv in the project root.")
        sys.exit(1)
    
    load_dotenv(repo_root / ".env")
    db_url = os.getenv("DATABASE_URL")
    
    print("Connecting to database...")
    conn = psycopg2.connect(db_url)
    cursor = conn.cursor()
    
    print("Fetching verses from database...")
    cursor.execute("""
        SELECT id, chapter_id, verse_number, english, hindi, sanskrit, transliteration
        FROM verses
        ORDER BY chapter_id, verse_number
    """)
    
    db_verses = {}
    for row in cursor.fetchall():
        verse_id, chapter_id, verse_number, english, hindi, sanskrit, transliteration = row
        key = f"{chapter_id}-{verse_number}"
        db_verses[key] = {
            'id': verse_id,
            'chapter': chapter_id,
            'verse': verse_number,
            'english': english or '',
            'hindi': hindi or '',
            'sanskrit': sanskrit or '',
            'transliteration': transliteration or ''
        }
    
    print(f"Found {len(db_verses)} verses in database")
    
    print("Reading CSV file...")
    csv_verses = []
    with csv_path.open('r', encoding='utf-8') as f:
        reader = csv.DictReader(f)
        for row in reader:
            csv_verses.append({
                'chapter': int(row['chapter']),
                'verse': int(row['verse']),
                'english': row['english'].strip(),
                'hindi': row['hindi'].strip(),
                'sanskrit': row['sanskrit'].strip(),
                'transliteration': row['transliteration'].strip()
            })
    
    print(f"Found {len(csv_verses)} verses in CSV")
    
    print("Loading sentence transformer model...")
    model = SentenceTransformer('all-MiniLM-L6-v2')
    print(f"Model loaded. Embedding dimension: {model.get_sentence_embedding_dimension()}")
    
    print("Generating embeddings...")
    verses_to_embed = []
    verse_keys = []
    
    for csv_verse in csv_verses:
        key = f"{csv_verse['chapter']}-{csv_verse['verse']}"
        if key in db_verses:
            verses_to_embed.append(csv_verse['english'])
            verse_keys.append(key)
    
    if not verses_to_embed:
        print("No verses found in database to embed!")
        sys.exit(1)
    
    embeddings = model.encode(verses_to_embed, show_progress_bar=True)
    
    print("Clearing existing embeddings...")
    cursor.execute("DELETE FROM verse_embeddings")
    
    print("Storing embeddings in PostgreSQL...")
    for i, key in enumerate(verse_keys):
        db_verse = db_verses[key]
        verse_id = db_verse['id']
        embedding = embeddings[i]
        
        embedding_str = '[' + ','.join(map(str, embedding)) + ']'
        
        cursor.execute("""
            INSERT INTO verse_embeddings (verse_id, embedding, model_name)
            VALUES (%s, %s, %s)
        """, (verse_id, embedding_str, 'all-MiniLM-L6-v2'))
    
    conn.commit()
    
    cursor.close()
    conn.close()
    
    print(f"Generated and stored embeddings for {len(embeddings)} verses in PostgreSQL")
    print("Embeddings stored with pgvector for efficient similarity search")


if __name__ == "__main__":
    main()
