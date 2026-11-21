package com.playingwithclouds.veil.ui.design

import androidx.compose.ui.graphics.vector.ImageVector
import com.adamglin.PhosphorIcons
import com.adamglin.phosphoricons.Fill
import com.adamglin.phosphoricons.Regular
import com.adamglin.phosphoricons.fill.BookmarkSimple as BookmarkSimpleFill
import com.adamglin.phosphoricons.fill.Books as BooksFill
import com.adamglin.phosphoricons.fill.Heart as HeartFill
import com.adamglin.phosphoricons.fill.House as HouseFill
import com.adamglin.phosphoricons.fill.Pause as PauseFill
import com.adamglin.phosphoricons.fill.Play as PlayFill
import com.adamglin.phosphoricons.fill.Images as ImagesFill
import com.adamglin.phosphoricons.fill.Record as RecordFill
import com.adamglin.phosphoricons.fill.Rss as RssFill
import com.adamglin.phosphoricons.fill.Stop as StopFill
import com.adamglin.phosphoricons.fill.ThumbsDown as ThumbsDownFill
import com.adamglin.phosphoricons.fill.ThumbsUp as ThumbsUpFill
import com.adamglin.phosphoricons.fill.Webcam as WebcamFill
import com.adamglin.phosphoricons.fill.Star as StarFill
import com.adamglin.phosphoricons.regular.Drop
import com.adamglin.phosphoricons.regular.Star
import com.adamglin.phosphoricons.regular.BookOpenText
import com.adamglin.phosphoricons.regular.Headphones
import com.adamglin.phosphoricons.regular.List as ListIcon
import com.adamglin.phosphoricons.regular.SquaresFour
import com.adamglin.phosphoricons.regular.ArrowClockwise
import com.adamglin.phosphoricons.regular.ArrowCounterClockwise
import com.adamglin.phosphoricons.regular.ArrowLeft
import com.adamglin.phosphoricons.regular.ArrowsMerge
import com.adamglin.phosphoricons.regular.Eye
import com.adamglin.phosphoricons.regular.FilmStrip
import com.adamglin.phosphoricons.regular.UserFocus
import com.adamglin.phosphoricons.regular.Webcam
import com.adamglin.phosphoricons.regular.BellRinging
import com.adamglin.phosphoricons.regular.BookmarkSimple
import com.adamglin.phosphoricons.regular.Books
import com.adamglin.phosphoricons.regular.Buildings
import com.adamglin.phosphoricons.regular.CaretRight
import com.adamglin.phosphoricons.regular.ArrowsOutSimple
import com.adamglin.phosphoricons.regular.CaretLineLeft
import com.adamglin.phosphoricons.regular.CaretLineRight
import com.adamglin.phosphoricons.regular.Check
import com.adamglin.phosphoricons.regular.ClockCounterClockwise
import com.adamglin.phosphoricons.regular.CornersIn
import com.adamglin.phosphoricons.regular.CornersOut
import com.adamglin.phosphoricons.regular.DownloadSimple
import com.adamglin.phosphoricons.regular.DotsThreeVertical
import com.adamglin.phosphoricons.regular.FolderSimplePlus
import com.adamglin.phosphoricons.regular.GearSix
import com.adamglin.phosphoricons.regular.Heart
import com.adamglin.phosphoricons.regular.House
import com.adamglin.phosphoricons.regular.DotsThreeVertical
import com.adamglin.phosphoricons.regular.Images
import com.adamglin.phosphoricons.regular.ListMagnifyingGlass
import com.adamglin.phosphoricons.regular.MagnifyingGlass
import com.adamglin.phosphoricons.regular.PencilSimple
import com.adamglin.phosphoricons.regular.PictureInPicture
import com.adamglin.phosphoricons.regular.ListPlus
import com.adamglin.phosphoricons.regular.Queue
import com.adamglin.phosphoricons.regular.Repeat
import com.adamglin.phosphoricons.regular.RepeatOnce
import com.adamglin.phosphoricons.regular.DotsSixVertical
import com.adamglin.phosphoricons.regular.Sparkle
import com.adamglin.phosphoricons.regular.SkipForward
import com.adamglin.phosphoricons.regular.FastForward
import com.adamglin.phosphoricons.regular.EyeSlash
import com.adamglin.phosphoricons.regular.ArrowSquareOut
import com.adamglin.phosphoricons.regular.Playlist
import com.adamglin.phosphoricons.regular.Plus
import com.adamglin.phosphoricons.regular.Prohibit
import com.adamglin.phosphoricons.regular.PuzzlePiece
import com.adamglin.phosphoricons.regular.Rss
import com.adamglin.phosphoricons.regular.Shuffle
import com.adamglin.phosphoricons.regular.SlidersHorizontal
import com.adamglin.phosphoricons.regular.Tag
import com.adamglin.phosphoricons.regular.Barcode
import com.adamglin.phosphoricons.regular.ThumbsDown
import com.adamglin.phosphoricons.regular.ThumbsUp
import com.adamglin.phosphoricons.regular.Trash
import com.adamglin.phosphoricons.regular.User
import com.adamglin.phosphoricons.regular.UsersThree
import com.adamglin.phosphoricons.regular.X

/**
 * The app's icon set (Phosphor). Screens take icons from here, never from Material icons, so the
 * look stays consistent; add an entry before using a new one.
 */
object VeilIcons {
    val PictureInPicture: ImageVector get() = PhosphorIcons.Regular.PictureInPicture
    val PlayNext: ImageVector get() = PhosphorIcons.Regular.ListPlus
    val Queue: ImageVector get() = PhosphorIcons.Regular.Queue
    val Repeat: ImageVector get() = PhosphorIcons.Regular.Repeat
    val RepeatOne: ImageVector get() = PhosphorIcons.Regular.RepeatOnce
    val DragHandle: ImageVector get() = PhosphorIcons.Regular.DotsSixVertical

    /** The scene model's doings: compilations, scene rules. */
    val Scenes: ImageVector get() = PhosphorIcons.Regular.Sparkle
    val SkipNext: ImageVector get() = PhosphorIcons.Regular.SkipForward
    val FastForward: ImageVector get() = PhosphorIcons.Regular.FastForward
    val NotInterested: ImageVector get() = PhosphorIcons.Regular.EyeSlash
    val OpenExternal: ImageVector get() = PhosphorIcons.Regular.ArrowSquareOut
    val SeekBack: ImageVector get() = PhosphorIcons.Regular.ArrowCounterClockwise
    val SeekForward: ImageVector get() = PhosphorIcons.Regular.ArrowClockwise
    val StepBack: ImageVector get() = PhosphorIcons.Regular.CaretLineLeft
    val StepForward: ImageVector get() = PhosphorIcons.Regular.CaretLineRight
    val ZoomToFill: ImageVector get() = PhosphorIcons.Regular.ArrowsOutSimple
    val Alternates: ImageVector get() = PhosphorIcons.Regular.ListMagnifyingGlass
    val Back: ImageVector get() = PhosphorIcons.Regular.ArrowLeft
    val Block: ImageVector get() = PhosphorIcons.Regular.Prohibit
    val Cams: ImageVector get() = PhosphorIcons.Regular.Webcam
    val CamsFilled: ImageVector get() = PhosphorIcons.Fill.WebcamFill
    val Audio: ImageVector get() = PhosphorIcons.Regular.Headphones
    val Stories: ImageVector get() = PhosphorIcons.Regular.BookOpenText
    val Categories: ImageVector get() = PhosphorIcons.Regular.SquaresFour
    val Menu: ImageVector get() = PhosphorIcons.Regular.ListIcon
    val O: ImageVector get() = PhosphorIcons.Regular.Drop
    val Star: ImageVector get() = PhosphorIcons.Regular.Star
    val StarFilled: ImageVector get() = PhosphorIcons.Fill.StarFill
    val FindVideo: ImageVector get() = PhosphorIcons.Regular.FilmStrip

    /** The shorties feed: a strip of moments. */
    val Shorts: ImageVector get() = PhosphorIcons.Regular.FilmStrip
    val Identify: ImageVector get() = PhosphorIcons.Regular.UserFocus
    val Merge: ImageVector get() = PhosphorIcons.Regular.ArrowsMerge
    val Record: ImageVector get() = PhosphorIcons.Fill.RecordFill
    val Stop: ImageVector get() = PhosphorIcons.Fill.StopFill
    val Viewers: ImageVector get() = PhosphorIcons.Regular.Eye
    val Bookmark: ImageVector get() = PhosphorIcons.Regular.BookmarkSimple
    val BookmarkFilled: ImageVector get() = PhosphorIcons.Fill.BookmarkSimpleFill
    val Check: ImageVector get() = PhosphorIcons.Regular.Check
    val Chevron: ImageVector get() = PhosphorIcons.Regular.CaretRight
    val Close: ImageVector get() = PhosphorIcons.Regular.X
    val CollectionAdd: ImageVector get() = PhosphorIcons.Regular.FolderSimplePlus
    val Collections: ImageVector get() = PhosphorIcons.Regular.Playlist
    val Delete: ImageVector get() = PhosphorIcons.Regular.Trash
    val Dislike: ImageVector get() = PhosphorIcons.Regular.ThumbsDown
    val DislikeFilled: ImageVector get() = PhosphorIcons.Fill.ThumbsDownFill
    val Download: ImageVector get() = PhosphorIcons.Regular.DownloadSimple
    val Edit: ImageVector get() = PhosphorIcons.Regular.PencilSimple
    val Follow: ImageVector get() = PhosphorIcons.Regular.BellRinging
    val ExitFullscreen: ImageVector get() = PhosphorIcons.Regular.CornersIn
    val Fullscreen: ImageVector get() = PhosphorIcons.Regular.CornersOut
    val Following: ImageVector get() = PhosphorIcons.Regular.Rss
    val FollowingFilled: ImageVector get() = PhosphorIcons.Fill.RssFill
    val Galleries: ImageVector get() = PhosphorIcons.Regular.Images
    val GalleriesFilled: ImageVector get() = PhosphorIcons.Fill.ImagesFill
    val Heart: ImageVector get() = PhosphorIcons.Regular.Heart
    val HeartFilled: ImageVector get() = PhosphorIcons.Fill.HeartFill
    val History: ImageVector get() = PhosphorIcons.Regular.ClockCounterClockwise
    val Home: ImageVector get() = PhosphorIcons.Regular.House
    val HomeFilled: ImageVector get() = PhosphorIcons.Fill.HouseFill
    val Library: ImageVector get() = PhosphorIcons.Regular.Books
    val Tune: ImageVector get() = PhosphorIcons.Regular.SlidersHorizontal
    val LibraryFilled: ImageVector get() = PhosphorIcons.Fill.BooksFill
    val Like: ImageVector get() = PhosphorIcons.Regular.ThumbsUp
    val LikeFilled: ImageVector get() = PhosphorIcons.Fill.ThumbsUpFill
    val More: ImageVector get() = PhosphorIcons.Regular.DotsThreeVertical
    val Pause: ImageVector get() = PhosphorIcons.Fill.PauseFill
    val Performer: ImageVector get() = PhosphorIcons.Regular.User
    val Performers: ImageVector get() = PhosphorIcons.Regular.UsersThree
    val Play: ImageVector get() = PhosphorIcons.Fill.PlayFill
    val Plugins: ImageVector get() = PhosphorIcons.Regular.PuzzlePiece
    val Plus: ImageVector get() = PhosphorIcons.Regular.Plus
    val Random: ImageVector get() = PhosphorIcons.Regular.Shuffle
    val Refresh: ImageVector get() = PhosphorIcons.Regular.ArrowClockwise
    val Search: ImageVector get() = PhosphorIcons.Regular.MagnifyingGlass
    val Settings: ImageVector get() = PhosphorIcons.Regular.GearSix
    val Studios: ImageVector get() = PhosphorIcons.Regular.Buildings
    val Tags: ImageVector get() = PhosphorIcons.Regular.Tag
    val Code: ImageVector get() = PhosphorIcons.Regular.Barcode
}
