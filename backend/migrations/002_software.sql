CREATE TABLE software_profiles (
 identity_id uuid PRIMARY KEY REFERENCES identities(id) ON DELETE CASCADE,
 tagline text NOT NULL DEFAULT '' CHECK (length(tagline)<=120),
 description text NOT NULL DEFAULT '' CHECK (length(description)<=5000),
 category text NOT NULL DEFAULT '' CHECK (length(category)<=60),
 license text NOT NULL DEFAULT '' CHECK (length(license)<=100),
 website_url text NOT NULL DEFAULT '' CHECK (length(website_url)<=2048),
 repository_url text NOT NULL DEFAULT '' CHECK (length(repository_url)<=2048),
 documentation_url text NOT NULL DEFAULT '' CHECK (length(documentation_url)<=2048),
 logo_url text NOT NULL DEFAULT '' CHECK (length(logo_url)<=2048),
 cover_url text NOT NULL DEFAULT '' CHECK (length(cover_url)<=2048),
 screenshots text[] NOT NULL DEFAULT '{}' CHECK (cardinality(screenshots)<=6),
 technologies text[] NOT NULL DEFAULT '{}' CHECK (cardinality(technologies)<=20),
 platforms text[] NOT NULL DEFAULT '{}' CHECK (cardinality(platforms)<=8),
 published boolean NOT NULL DEFAULT false,
 updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK (NOT published OR (length(trim(tagline))>0 AND length(trim(category))>0))
);
INSERT INTO software_profiles(identity_id) SELECT id FROM identities WHERE kind='software';
CREATE FUNCTION initialize_software_profile() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.kind='software' THEN
  INSERT INTO software_profiles(identity_id) VALUES(NEW.id);
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER software_profile_on_identity AFTER INSERT ON identities FOR EACH ROW EXECUTE FUNCTION initialize_software_profile();
CREATE INDEX software_public_idx ON software_profiles(identity_id) WHERE published;
