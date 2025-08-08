package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

// Core Game Types
type Vector2 struct {
	X, Y float64
}

type Color struct {
	R, G, B, A uint8
}

// Player Stats
type Stats struct {
	Health     float64
	MaxHealth  float64
	Mana       float64
	MaxMana    float64
	Stamina    float64
	MaxStamina float64
}

// Movement States
type MovementState int

const (
	Walking MovementState = iota
	Jumping
	Crouching
	Running
	Dashing
	AirDashing
	Sliding
)

// Magic Types
type MagicType string

const (
	Water   MagicType = "water"
	Fire    MagicType = "fire"
	Ice     MagicType = "ice"
	Lava    MagicType = "lava"
	Abyss   MagicType = "abyss"
	Poison  MagicType = "poison"
	Decay   MagicType = "decay"
	Healing MagicType = "healing"
	Light   MagicType = "light"
)

// Inventory System
type ItemType int

const (
	Soul ItemType = iota
	Rune
	Infusion
	Weapon
	Armor
	Consumable
)

type Item struct {
	ID          int
	Name        string
	Type        ItemType
	MagicType   MagicType
	Power       float64
	Description string
	Stackable   bool
	Count       int
}

type ArmorSlot int

const (
	Head ArmorSlot = iota
	Neck
	Arms
	Hands
	Fingers
	Chest
	Waist
	Legs
	Feet
)

type Inventory struct {
	MainSlots  [16]*Item // 4x4 grid
	MainHand   *Item
	OffHand    *Item
	ArmorSlots [9]*Item // Head, Neck, Arms, Hands, Fingers, Chest, Waist, Legs, Feet
}

// Spell System
type RunePath int

const (
	Straight RunePath = iota
	Arc
	Homing
	Spiral
	Chaos
	Split
	Chain
	Burst
)

type Spell struct {
	ID          int
	Name        string
	Soul        *Item
	Rune        *Item
	Infusion    *Item
	BasePower   float64
	MagicType   MagicType
	Path        RunePath
	ManaCost    float64
	CastTime    float64
	Description string
}

type SpellEffect struct {
	Position    Vector2
	Velocity    Vector2
	Spell       *Spell
	Age         float64
	MaxAge      float64
	Particles   []Particle
	Active      bool
	ChaosOffset float64
}

// Particle System for Magical Effects
type Particle struct {
	Position Vector2
	Velocity Vector2
	Age      float64
	MaxAge   float64
	Size     float64
	Color    Color
	Active   bool
}

// Player Character - Semo the Black Jackal
type Player struct {
	Position      Vector2
	Velocity      Vector2
	Stats         Stats
	Inventory     Inventory
	KnownSpells   []Spell
	EquippedSpell *Spell
	MovementState MovementState
	FacingRight   bool
	OnGround      bool
	JumpCount     int
	MaxJumps      int
	DashCooldown  float64
	SpellEffects  []SpellEffect
}

// Enemy System
type EnemyType int

const (
	InfectedSoul EnemyType = iota
	NightmareBeast
	Boss
)

type Enemy struct {
	ID           int
	Type         EnemyType
	Position     Vector2
	Velocity     Vector2
	Stats        Stats
	SpellEffects []SpellEffect
	AI           AIState
	Infected     bool
}

type AIState int

const (
	Idle AIState = iota
	Patrol
	Chase
	Attack
	Stunned
)

// Game World
type World struct {
	Player   Player
	Enemies  []Enemy
	Items    []Item
	Width    float64
	Height   float64
	Gravity  float64
	Sections []WorldSection
}

type WorldSection struct {
	Name        string
	Position    Vector2
	Size        Vector2
	Boss        *Enemy
	Cleared     bool
	Accessible  bool
	Description string
}

// Game Engine
type Game struct {
	World        World
	DeltaTime    float64
	TotalTime    float64
	SpellCrafter SpellCrafter
	ItemDB       map[int]*Item
	SpellDB      map[int]*Spell
}

type SpellCrafter struct {
	Soul     *Item
	Rune     *Item
	Infusion *Item
	Active   bool
}

// Initialize Game
func NewGame() *Game {
	game := &Game{
		ItemDB:  make(map[int]*Item),
		SpellDB: make(map[int]*Spell),
	}

	game.initializeItems()
	game.initializeWorld()
	game.initializePlayer()

	return game
}

func (g *Game) initializeItems() {
	// Sample Souls
	g.ItemDB[1] = &Item{ID: 1, Name: "Clay Soul", Type: Soul, Power: 10, Description: "A soul infused clay fragment"}
	g.ItemDB[2] = &Item{ID: 2, Name: "Obsidian Soul", Type: Soul, Power: 25, Description: "A dark volcanic glass soul"}
	g.ItemDB[3] = &Item{ID: 3, Name: "Diamond Soul", Type: Soul, Power: 50, Description: "A brilliant crystalline soul"}

	// Sample Runes
	g.ItemDB[10] = &Item{ID: 10, Name: "Straight Rune", Type: Rune, Description: "Guides spells in straight lines"}
	g.ItemDB[11] = &Item{ID: 11, Name: "Chaos Rune", Type: Rune, Description: "Unpredictable magical paths"}
	g.ItemDB[12] = &Item{ID: 12, Name: "Homing Rune", Type: Rune, Description: "Seeks nearby enemies"}

	// Sample Infusions
	g.ItemDB[20] = &Item{ID: 20, Name: "Fire Essence", Type: Infusion, MagicType: Fire, Description: "Burns with inner flame"}
	g.ItemDB[21] = &Item{ID: 21, Name: "Ice Shard", Type: Infusion, MagicType: Ice, Description: "Freezes the soul"}
	g.ItemDB[22] = &Item{ID: 22, Name: "Abyssal Fragment", Type: Infusion, MagicType: Abyss, Description: "Contains the void"}
}

func (g *Game) initializeWorld() {
	g.World = World{
		Width:   2000,
		Height:  1000,
		Gravity: 981, // pixels per second squared
		Sections: []WorldSection{
			{Name: "The Entrance", Position: Vector2{0, 0}, Size: Vector2{500, 300}, Accessible: true},
			{Name: "Corrupted Gardens", Position: Vector2{500, 0}, Size: Vector2{600, 400}, Accessible: false},
			{Name: "The Abyss Chamber", Position: Vector2{1100, 200}, Size: Vector2{400, 600}, Accessible: false},
		},
	}
}

func (g *Game) initializePlayer() {
	g.World.Player = Player{
		Position: Vector2{100, 100},
		Stats: Stats{
			Health:     100,
			MaxHealth:  100,
			Mana:       50,
			MaxMana:    50,
			Stamina:    100,
			MaxStamina: 100,
		},
		MaxJumps:     2,
		FacingRight:  true,
		KnownSpells:  make([]Spell, 0),
		SpellEffects: make([]SpellEffect, 0),
	}

	// Give player starting items
	g.World.Player.Inventory.MainSlots[0] = g.ItemDB[1]  // Clay Soul
	g.World.Player.Inventory.MainSlots[1] = g.ItemDB[10] // Straight Rune
	g.World.Player.Inventory.MainSlots[2] = g.ItemDB[20] // Fire Essence
}

// Movement System
func (p *Player) UpdateMovement(deltaTime float64, input InputState) {
	// Horizontal movement
	acceleration := 500.0
	maxSpeed := 200.0
	friction := 800.0

	if input.Left && !input.Right {
		p.Velocity.X -= acceleration * deltaTime
		p.FacingRight = false
	} else if input.Right && !input.Left {
		p.Velocity.X += acceleration * deltaTime
		p.FacingRight = true
	} else {
		// Apply friction
		if p.Velocity.X > 0 {
			p.Velocity.X = math.Max(0, p.Velocity.X-friction*deltaTime)
		} else {
			p.Velocity.X = math.Min(0, p.Velocity.X+friction*deltaTime)
		}
	}

	// Speed limiting
	if input.Run && p.Stats.Stamina > 0 {
		maxSpeed = 350.0
		p.Stats.Stamina -= 20 * deltaTime
	}

	if p.Velocity.X > maxSpeed {
		p.Velocity.X = maxSpeed
	} else if p.Velocity.X < -maxSpeed {
		p.Velocity.X = -maxSpeed
	}

	// Jumping
	if input.Jump && p.JumpCount < p.MaxJumps {
		p.Velocity.Y = -400 // Jump velocity
		p.JumpCount++
		p.OnGround = false
		p.Stats.Stamina -= 10
	}

	// Dashing
	if input.Dash && p.DashCooldown <= 0 {
		dashSpeed := 500.0
		if p.FacingRight {
			p.Velocity.X = dashSpeed
		} else {
			p.Velocity.X = -dashSpeed
		}
		p.DashCooldown = 1.0
		p.Stats.Stamina -= 25
	}

	if p.DashCooldown > 0 {
		p.DashCooldown -= deltaTime
	}
}

// Spell Crafting System
func (sc *SpellCrafter) CraftSpell() *Spell {
	if sc.Soul == nil || sc.Rune == nil || sc.Infusion == nil {
		return nil
	}

	spell := &Spell{
		ID:        rand.Intn(10000),
		Soul:      sc.Soul,
		Rune:      sc.Rune,
		Infusion:  sc.Infusion,
		BasePower: sc.Soul.Power,
		MagicType: sc.Infusion.MagicType,
		ManaCost:  sc.Soul.Power * 0.5,
		CastTime:  1.0,
	}

	// Determine path based on rune
	switch sc.Rune.Name {
	case "Straight Rune":
		spell.Path = Straight
	case "Chaos Rune":
		spell.Path = Chaos
	case "Homing Rune":
		spell.Path = Homing
	}

	// Generate spell name
	spell.Name = fmt.Sprintf("%s %s %s", sc.Infusion.MagicType, sc.Rune.Name[:len(sc.Rune.Name)-5], "Spell")
	spell.Description = fmt.Sprintf("A %s spell that follows a %s path", spell.MagicType, spell.Path)

	// If infusion is a weapon, boost power
	if sc.Infusion.Type == Weapon {
		spell.BasePower += sc.Infusion.Power
	}

	return spell
}

// Combat System
func (p *Player) CastSpell(spell *Spell, target Vector2) {
	if p.Stats.Mana < spell.ManaCost {
		return
	}

	p.Stats.Mana -= spell.ManaCost

	effect := SpellEffect{
		Position: p.Position,
		Velocity: Vector2{
			X: (target.X - p.Position.X),
			Y: (target.Y - p.Position.Y),
		},
		Spell:       spell,
		Age:         0,
		MaxAge:      5.0,
		Active:      true,
		ChaosOffset: rand.Float64() * 2 * math.Pi,
		Particles:   make([]Particle, 0),
	}

	// Normalize velocity
	length := math.Sqrt(effect.Velocity.X*effect.Velocity.X + effect.Velocity.Y*effect.Velocity.Y)
	if length > 0 {
		effect.Velocity.X = (effect.Velocity.X / length) * 300 // Base spell speed
		effect.Velocity.Y = (effect.Velocity.Y / length) * 300
	}

	p.SpellEffects = append(p.SpellEffects, effect)
}

// Particle System
func (se *SpellEffect) UpdateParticles(deltaTime float64) {
	// Add new particles
	if rand.Float64() < 0.8 {
		particle := Particle{
			Position: se.Position,
			Velocity: Vector2{
				X: (rand.Float64() - 0.5) * 100,
				Y: (rand.Float64() - 0.5) * 100,
			},
			Age:    0,
			MaxAge: 2.0,
			Size:   rand.Float64()*3 + 1,
			Active: true,
		}

		// Set particle color based on magic type
		switch se.Spell.MagicType {
		case Fire:
			particle.Color = Color{255, 100, 0, 255}
		case Ice:
			particle.Color = Color{100, 150, 255, 255}
		case Abyss:
			particle.Color = Color{50, 0, 100, 255}
		default:
			particle.Color = Color{255, 255, 255, 255}
		}

		se.Particles = append(se.Particles, particle)
	}

	// Update existing particles
	for i := len(se.Particles) - 1; i >= 0; i-- {
		p := &se.Particles[i]
		p.Age += deltaTime
		p.Position.X += p.Velocity.X * deltaTime
		p.Position.Y += p.Velocity.Y * deltaTime

		// Fade out over time
		fade := 1.0 - (p.Age / p.MaxAge)
		p.Color.A = uint8(float64(p.Color.A) * fade)

		if p.Age >= p.MaxAge {
			// Remove particle
			se.Particles = append(se.Particles[:i], se.Particles[i+1:]...)
		}
	}
}

// Input System
type InputState struct {
	Left             bool
	Right            bool
	Jump             bool
	Crouch           bool
	Run              bool
	Dash             bool
	Attack           bool
	OpenSpellCrafter bool
	MousePos         Vector2
}

// Game Update Loop
func (g *Game) Update(input InputState) {
	g.DeltaTime = 1.0 / 60.0 // 60 FPS
	g.TotalTime += g.DeltaTime

	// Update player
	g.World.Player.UpdateMovement(g.DeltaTime, input)

	// Apply gravity
	if !g.World.Player.OnGround {
		g.World.Player.Velocity.Y += g.World.Gravity * g.DeltaTime
	}

	// Update position
	g.World.Player.Position.X += g.World.Player.Velocity.X * g.DeltaTime
	g.World.Player.Position.Y += g.World.Player.Velocity.Y * g.DeltaTime

	// Simple ground collision
	if g.World.Player.Position.Y > 400 {
		g.World.Player.Position.Y = 400
		g.World.Player.Velocity.Y = 0
		g.World.Player.OnGround = true
		g.World.Player.JumpCount = 0
	}

	// Regenerate stamina and mana
	if g.World.Player.Stats.Stamina < g.World.Player.Stats.MaxStamina {
		g.World.Player.Stats.Stamina = math.Min(g.World.Player.Stats.MaxStamina,
			g.World.Player.Stats.Stamina+30*g.DeltaTime)
	}

	if g.World.Player.Stats.Mana < g.World.Player.Stats.MaxMana {
		g.World.Player.Stats.Mana = math.Min(g.World.Player.Stats.MaxMana,
			g.World.Player.Stats.Mana+10*g.DeltaTime)
	}

	// Handle spell casting
	if input.Attack && g.World.Player.EquippedSpell != nil {
		g.World.Player.CastSpell(g.World.Player.EquippedSpell, input.MousePos)
	}

	// Update spell effects
	g.updateSpellEffects()

	// Handle spell crafter toggle
	if input.OpenSpellCrafter {
		g.SpellCrafter.Active = !g.SpellCrafter.Active
	}
}

func (g *Game) updateSpellEffects() {
	for i := len(g.World.Player.SpellEffects) - 1; i >= 0; i-- {
		effect := &g.World.Player.SpellEffects[i]
		effect.Age += g.DeltaTime

		// Update position based on spell path
		switch effect.Spell.Path {
		case Straight:
			effect.Position.X += effect.Velocity.X * g.DeltaTime
			effect.Position.Y += effect.Velocity.Y * g.DeltaTime

		case Chaos:
			// Chaotic movement with sine wave perturbation
			effect.ChaosOffset += g.DeltaTime * 5
			chaosX := math.Sin(effect.ChaosOffset) * 50
			chaosY := math.Cos(effect.ChaosOffset*1.3) * 30

			effect.Position.X += (effect.Velocity.X + chaosX) * g.DeltaTime
			effect.Position.Y += (effect.Velocity.Y + chaosY) * g.DeltaTime

		case Homing:
			// Simple homing toward nearest enemy (placeholder)
			if len(g.World.Enemies) > 0 {
				target := g.World.Enemies[0].Position
				dx := target.X - effect.Position.X
				dy := target.Y - effect.Position.Y

				length := math.Sqrt(dx*dx + dy*dy)
				if length > 0 {
					effect.Velocity.X += (dx / length) * 200 * g.DeltaTime
					effect.Velocity.Y += (dy / length) * 200 * g.DeltaTime
				}
			}
			effect.Position.X += effect.Velocity.X * g.DeltaTime
			effect.Position.Y += effect.Velocity.Y * g.DeltaTime
		}

		// Update particles
		effect.UpdateParticles(g.DeltaTime)

		// Remove expired effects
		if effect.Age >= effect.MaxAge {
			g.World.Player.SpellEffects = append(g.World.Player.SpellEffects[:i],
				g.World.Player.SpellEffects[i+1:]...)
		}
	}
}

// Display Functions (Console-based for now)
func (g *Game) DisplayStatus() {
	fmt.Printf("\n=== SOULTHORNE ===\n")
	fmt.Printf("Semo the Black Jackal\n")
	fmt.Printf("Position: (%.1f, %.1f)\n", g.World.Player.Position.X, g.World.Player.Position.Y)
	fmt.Printf("Health: %.1f/%.1f\n", g.World.Player.Stats.Health, g.World.Player.Stats.MaxHealth)
	fmt.Printf("Mana: %.1f/%.1f\n", g.World.Player.Stats.Mana, g.World.Player.Stats.MaxMana)
	fmt.Printf("Stamina: %.1f/%.1f\n", g.World.Player.Stats.Stamina, g.World.Player.Stats.MaxStamina)
	fmt.Printf("Active Spell Effects: %d\n", len(g.World.Player.SpellEffects))

	if g.SpellCrafter.Active {
		fmt.Printf("\n--- SPELL CRAFTER ---\n")
		if g.SpellCrafter.Soul != nil {
			fmt.Printf("Soul: %s (Power: %.0f)\n", g.SpellCrafter.Soul.Name, g.SpellCrafter.Soul.Power)
		}
		if g.SpellCrafter.Rune != nil {
			fmt.Printf("Rune: %s\n", g.SpellCrafter.Rune.Name)
		}
		if g.SpellCrafter.Infusion != nil {
			fmt.Printf("Infusion: %s (%s)\n", g.SpellCrafter.Infusion.Name, g.SpellCrafter.Infusion.MagicType)
		}

		if spell := g.SpellCrafter.CraftSpell(); spell != nil {
			fmt.Printf("Craftable: %s (%.0f power, %.1f mana)\n", spell.Name, spell.BasePower, spell.ManaCost)
		}
	}
}

func (g *Game) DisplayInventory() {
	fmt.Printf("\n--- INVENTORY ---\n")
	for i, item := range g.World.Player.Inventory.MainSlots {
		if item != nil {
			fmt.Printf("Slot %d: %s\n", i+1, item.Name)
		}
	}
}

// Main game demo
func main() {
	fmt.Println("Initializing Soulthorne...")

	game := NewGame()

	// Simulate some game interactions
	fmt.Println("\n=== GAME DEMO ===")

	// Show initial status
	game.DisplayStatus()
	game.DisplayInventory()

	// Simulate spell crafting
	fmt.Println("\n--- Crafting a spell ---")
	game.SpellCrafter.Active = true
	game.SpellCrafter.Soul = game.World.Player.Inventory.MainSlots[0]     // Clay Soul
	game.SpellCrafter.Rune = game.World.Player.Inventory.MainSlots[1]     // Straight Rune
	game.SpellCrafter.Infusion = game.World.Player.Inventory.MainSlots[2] // Fire Essence

	spell := game.SpellCrafter.CraftSpell()
	if spell != nil {
		fmt.Printf("Successfully crafted: %s\n", spell.Name)
		fmt.Printf("Description: %s\n", spell.Description)
		game.World.Player.EquippedSpell = spell
		game.World.Player.KnownSpells = append(game.World.Player.KnownSpells, *spell)
	}

	// Simulate casting spell
	fmt.Println("\n--- Casting spell ---")
	target := Vector2{200, 300}
	game.World.Player.CastSpell(spell, target)

	// Simulate a few game updates
	input := InputState{
		Right:    true,
		MousePos: Vector2{300, 250},
	}

	for i := 0; i < 5; i++ {
		game.Update(input)
		time.Sleep(100 * time.Millisecond)
	}

	game.DisplayStatus()

	fmt.Println("\nSoulthorne framework initialized!")
	fmt.Println("This is a foundational implementation with:")
	fmt.Println("- Player movement system (walk, jump, dash)")
	fmt.Println("- Stats system (Health, Mana, Stamina)")
	fmt.Println("- Spell crafting with Soul + Rune + Infusion")
	fmt.Println("- Real-time particle effects for spells")
	fmt.Println("- Inventory system with armor slots")
	fmt.Println("- Chaotic spell paths and targeting")
	fmt.Println("- Basic world structure for metroidvania progression")
}
