package paths

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPathsInAGame(t *testing.T) {
	const rock InGame = "assets/rocks/big.glb"
	assert.Equal(t, InGame("assets/rocks"), rock.Folder())
	assert.Equal(t, InGame("big.glb"), rock.Base())
	assert.Equal(t, InGame("rocks/big.glb"), rock.From("assets"))
	assert.Equal(t, rock, rock.From("assets").In("assets"))
	assert.Equal(t, InGame("assets/skin.png"), InGame("../skin.png").In(rock.Folder()), "as a model names its image")
	assert.Equal(t, filepath.Join("game", "assets", "rocks", "big.glb"), rock.OnDisk("game"))
	assert.True(t, rock.IsSet())
	assert.False(t, NoFile.IsSet())
}

func TestWhatIsInAFolder(t *testing.T) {
	assert.True(t, InGame("data/towers.toml").IsIn("data"))
	assert.True(t, InGame("data/old/towers.toml").IsIn("data"))
	assert.False(t, InGame("database.toml").IsIn("data"), "its name only begins like that")
	assert.False(t, InGame("data").IsIn("data"))
}
