# DeviceVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Active** | Pointer to **bool** | Mark whether the device is activated: When license (specific to cloud base) is false, the status column shows the pre-bound status. When it is true or null, the status column displays as it originally did. | [optional] 
**AddedInAdvanced** | Pointer to **bool** | Whether the device is added in advanced. | [optional] 
**Address** | Pointer to **string** | Address | [optional] 
**AdoptFailType** | Pointer to **int32** | Adopt fail reason should be a value as follows: -1:adopt timeout;-2:user/password error | [optional] 
**AdoptedTime** | Pointer to **int64** | Time when the device was adopted. | [optional] 
**Category** | Pointer to **string** | Category of license.When activating in bulk for the pro site, the front end can only select the same type for bulk activation. | [optional] 
**ChildrenList** | Pointer to [**[]DeviceVO**](DeviceVO.md) | List of child devices of this device. | [optional] 
**ClientNum** | Pointer to **int32** | Number of clients. | [optional] 
**CombinedGateway** | Pointer to **bool** | Is it an combined gateway? | [optional] 
**Compatible** | Pointer to **int32** | Device firmware and controller compatibility type.Compatible should be a value as follows: 0:COMPATIBLE;1:HIGH_MAJOR_VER;2:LOW_MAJOR_VER;3:HIGH_MINOR_VER;4:LOW_MINOR_VER;7:HIGH_COMPONENT_VER;10:DEVICE_NOT_COMPATIBLE;11:HIGH_ADOPT_COMMPONENT;12:DEVICE_CATEGORY_NOT_COMPATIBLE;14:DEVICE_NOT_COMPATIBLE_IN_CLUSTER | [optional] 
**CompoundModel** | Pointer to **string** | Model complex used in the backend.Ap：model+(country)+modelVersion,  EAP225(EU) v3.0 Ap: specialModel+modelVersion, EAP225-Outdoor-1a20a950b8d950e8 v1.0  Gateway/Switch：model+modelVersion, Osg v3.0 | [optional] 
**ConfigSyncStatus** | Pointer to **int32** | Device configuration synchronization status , including: 0: noConfig (No configuration) 1: success (Success) 2: fail (Failure) 3: info (Information) 4: configuring (Configuring) 5: preConfig (Pre-configuration) | [optional] 
**CpuUtil** | Pointer to **int32** | Cpu utilization | [optional] 
**CustomId** | Pointer to **string** | Customer ID | [optional] 
**CustomName** | Pointer to **string** | Customer name displayed in MSP mode | [optional] 
**DataFromDb** | Pointer to **bool** | Whether the data is read from the database. | [optional] 
**Description** | Pointer to **string** | Device description. | [optional] 
**DeviceId** | Pointer to **int64** | Device ID. | [optional] 
**DeviceKey** | Pointer to **string** | Unique key of the device. | [optional] 
**DeviceSeriesType** | Pointer to **int32** | Device type should be a value as follows:0:advanced,1:pro | [optional] 
**Download** | Pointer to **int64** | Real-time total downstream traffic (bytes). | [optional] 
**DueTime** | Pointer to **int64** | Expire timestamp of license(cloud base exclusive) | [optional] 
**DueTimeLeft** | Pointer to **int64** | Milliseconds from the current moment to the expiration time(cloud base exclusive) | [optional] 
**Duplex** | Pointer to **int32** | Duplex should be a value as follows:0:Auto,1:Half, 2:Full | [optional] 
**EcspFirstVersion** | Pointer to **int32** | Ecsp first version | [optional] 
**Eos** | Pointer to **int64** | End of support time of device(CBC exclusive) | [optional] 
**Eost** | Pointer to **int64** | End of service time of device(CBC exclusive) | [optional] 
**Es** | Pointer to **bool** | Whether it is Agile Series Switch | [optional] 
**Factory** | Pointer to **bool** | Whether the device is a factory device. | [optional] 
**FeatureLimit** | Pointer to [**ApFeatureLimitVO**](ApFeatureLimitVO.md) | Functions that need to be restricted under the current power supply mode. | [optional] 
**FirmwareVersion** | Pointer to **string** | Version of firmware,for example:2.5.0 Build 20190118 Rel. 64821 | [optional] 
**FwDownload** | Pointer to **bool** | Whether the device is downloading firmware | [optional] 
**HealthScore** | Pointer to **int32** | -4: calculating; -3: disconnected; -2: no managed; -1~0: no data; 1~3: poor; 4~7: fair; 8~10 good. | [optional] 
**HealthScoreTime** | Pointer to **int64** | The time of healthScore | [optional] 
**HwVersion** | Pointer to **string** | Version of hardware,for example 1.0 | [optional] 
**InWhitelist** | Pointer to **bool** | Whether the device is in white list | [optional] 
**Incidents** | Pointer to **int32** | incident number | [optional] 
**Ip** | Pointer to **string** | Ip address,such as 192.168.0.105 | [optional] 
**Ippt** | Pointer to **bool** | Whether it is LTE Backup | [optional] 
**IpptPreconfig** | Pointer to **bool** | Whether the device is pre-configured in IPPT mode. | [optional] 
**Ipv6List** | Pointer to **[]string** | Ipv6 address List | [optional] 
**LastSeen** | Pointer to **int64** | Last active time. | [optional] 
**LatestVersion** | Pointer to **string** | Latest firmware version | [optional] 
**LicenseStatus** | Pointer to **int32** | License status should be a value as follows:0: unActive 1: Unbind 2: Expired 3: active If there is a value and it is not 3, display the Active button. license (specific to cloud base). | [optional] 
**LicenseUnbindingLimit** | Pointer to **int32** | Remaining unbind count for license on detail Page of device(cloud base exclusive) | [optional] 
**LinkSpeed** | Pointer to **int32** | Link speed | [optional] 
**LocateEnable** | Pointer to **bool** | Whether locate function is enabled | [optional] 
**Location** | Pointer to [**LocationVO**](LocationVO.md) | Device location information on the map; null indicates unplaced. | [optional] 
**LongTermStatus** | Pointer to **int32** | The long-term status of a device refers to the statuses in DeviceStatusEnum other than the device&#39;s transitional status | [optional] 
**Mac** | Pointer to **string** | Mac address | [optional] 
**MemUtil** | Pointer to **int32** | Memory utilization | [optional] 
**Model** | Pointer to **string** | Model, such as EAP225. | [optional] 
**ModelVersion** | Pointer to **string** | Model version of device,for example:3.0 | [optional] 
**Name** | Pointer to **string** | Default uses the MAC address as the name. | [optional] 
**NeedUpgrade** | Pointer to **bool** | Whether the device needs upgrade | [optional] 
**OnlineUpgradeStatus** | Pointer to **int32** | Device online upgrade status should be a value as follows: 0:IDLE,1:DOWNLOADING,2:UPGRADING | [optional] 
**OutOfSync** | Pointer to **int32** | Whether the device is out of sync. 1: out of sync | [optional] 
**PackageCaptureStatus** | Pointer to **int32** | Packet capture status of the device. Default is 0. | [optional] 
**PowerInsufficientTips** | Pointer to **string** | Custom tip shown when the device power supply is insufficient. | [optional] 
**PowerMode** | Pointer to **int32** | AP power mode.The power supply types are as follows: 0: DC power supply 1: 802.3bt power supply 2: 802.3at power supply 3: 802.3af power supply 4: Switch power supply (display restart) | [optional] 
**PowerModeList** | Pointer to **[]int32** | Indicating the power supply modes for AP devices across frequency bands, with array indices corresponding to the frequency bands: 0: 2.4G 1: 5G/5G1 2: 5G2 3: 6G. The corresponding values for power supply modes are: 0: Normal operation 1: Power limited 2: Frequency band disabled | [optional] 
**PowerStatus** | Pointer to **int32** | Device overall power status: 0 sufficient, 1 insufficient. | [optional] 
**PreConfigErrorCode** | Pointer to **int32** | When the pre-added devices cannot properly pass through, an error will be returned. | [optional] 
**PreConfigRetryType** | Pointer to **int32** | When retrying the path through, if there is a value, the front end will display a retry button. The types are: 1:Requires password input.2: No password input needed. | [optional] 
**PublicIp** | Pointer to **string** | Public ip address | [optional] 
**ReplaceDeviceInfo** | Pointer to [**DeviceReplaceSettingVO**](DeviceReplaceSettingVO.md) | Information about the device replacement settings. | [optional] 
**Resource** | Pointer to **int32** | Data source.Resource should be a value as follows: 0:new created;1:from template;2:override | [optional] 
**ShowModel** | Pointer to **string** | Model complex shown in the front end.Ap：model+(country)+modelVersion,EAP225(EU) v3.0  Gateway/Switch：model+modelVersion,Osg v3.0 | [optional] 
**Site** | Pointer to **string** | \&quot;Site of the device\&quot; | [optional] 
**SiteName** | Pointer to **string** | Site name | [optional] 
**Sn** | Pointer to **string** | SN code of device | [optional] 
**SpecialModel** | Pointer to **string** | Special device model,for example:EAP225-Outdoor-1a20a950b8d950e8 | [optional] 
**Status** | Pointer to **int32** | Status of device,status should be a value as follows: 0:Disconnected;1:Disconnected(Migrating);10:Provisioning;11:Configuring;12:Upgrading;13:Rebooting;14:Connected;15:Connected(Wireless);16:Connected(Migrating);17:Connected(Wireless,Migrating);20:Pending;21:Pending(Wireless);22:Adopting;23:Adopting(Wireless);24:Adopt Failed;25:Adopt Failed(Wireless);26:Managed By Others;27:Managed By Others(Wireless);30:Heartbeat Missed;31:Heartbeat Missed(Wireless);32:Heartbeat Missed(Migrating);33:Heartbeat Missed(Wireless,Migrating);40:Isolated;41:Isolated(Migrating);50:Slice Configuring;100:Repeated;101:Not Initialized;102:Unsupport Firmware | [optional] 
**StatusCategory** | Pointer to **int32** | Category of device status,statusCategory should be a value as follows: 0:Disconnected;1:Connected;2:Pending;3:Heartbeat Missed;4:Isolated | [optional] 
**SubDevType** | Pointer to **int32** | Device subtype, indicating a special device type for wireless routers. This field is not present for ordinary devices, where 1 represents a wireless router. | [optional] 
**SupportAnomaly** | Pointer to **bool** | Whether the device firmware support intelligent anomaly detection | [optional] 
**SupportEsHealth** | Pointer to **bool** | Whether the device firmware support health, only for easy switch device | [optional] 
**SupportHealth** | Pointer to **bool** | Whether the device firmware support health | [optional] 
**SupportIppt** | Pointer to **bool** | Whether the device supports IPPT mode. | [optional] 
**SupportRunningConfig** | Pointer to **bool** | Whether the device supports show running config. | [optional] 
**SwitchConsistent** | Pointer to **bool** | Whether the device can be adopted by the site. | [optional] 
**TagName** | Pointer to **string** | Device tag name | [optional] 
**TagNameList** | Pointer to **[]string** | Device tag name list | [optional] 
**Type** | Pointer to **string** | Device type:ap、gateway、switch、olt | [optional] 
**UplinkDeviceMac** | Pointer to **string** | Uplink device mac | [optional] 
**UplinkDeviceName** | Pointer to **string** | Uplink device mac name | [optional] 
**UplinkDevicePort** | Pointer to **string** | Uplink device port | [optional] 
**Upload** | Pointer to **int64** | Real-time total upstream traffic (bytes). | [optional] 
**Uptime** | Pointer to **string** | Device uptime | [optional] 
**UptimeLong** | Pointer to **int64** | Runtime duration, in seconds (s). | [optional] 
**Version** | Pointer to **string** | Software version, such as \&quot;2.5.0,\&quot; extracted from DeviceDO.firmwareVersion - \&quot;2.5.0 Build 20190118 Rel. 64821.\&quot; | [optional] 
**WirelessRouter** | Pointer to **bool** | Indicates whether it is a wireless router; it is true only when this device is a wireless router. | [optional] 

## Methods

### NewDeviceVO

`func NewDeviceVO() *DeviceVO`

NewDeviceVO instantiates a new DeviceVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceVOWithDefaults

`func NewDeviceVOWithDefaults() *DeviceVO`

NewDeviceVOWithDefaults instantiates a new DeviceVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActive

`func (o *DeviceVO) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *DeviceVO) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *DeviceVO) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *DeviceVO) HasActive() bool`

HasActive returns a boolean if a field has been set.

### GetAddedInAdvanced

`func (o *DeviceVO) GetAddedInAdvanced() bool`

GetAddedInAdvanced returns the AddedInAdvanced field if non-nil, zero value otherwise.

### GetAddedInAdvancedOk

`func (o *DeviceVO) GetAddedInAdvancedOk() (*bool, bool)`

GetAddedInAdvancedOk returns a tuple with the AddedInAdvanced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddedInAdvanced

`func (o *DeviceVO) SetAddedInAdvanced(v bool)`

SetAddedInAdvanced sets AddedInAdvanced field to given value.

### HasAddedInAdvanced

`func (o *DeviceVO) HasAddedInAdvanced() bool`

HasAddedInAdvanced returns a boolean if a field has been set.

### GetAddress

`func (o *DeviceVO) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *DeviceVO) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *DeviceVO) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *DeviceVO) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetAdoptFailType

`func (o *DeviceVO) GetAdoptFailType() int32`

GetAdoptFailType returns the AdoptFailType field if non-nil, zero value otherwise.

### GetAdoptFailTypeOk

`func (o *DeviceVO) GetAdoptFailTypeOk() (*int32, bool)`

GetAdoptFailTypeOk returns a tuple with the AdoptFailType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptFailType

`func (o *DeviceVO) SetAdoptFailType(v int32)`

SetAdoptFailType sets AdoptFailType field to given value.

### HasAdoptFailType

`func (o *DeviceVO) HasAdoptFailType() bool`

HasAdoptFailType returns a boolean if a field has been set.

### GetAdoptedTime

`func (o *DeviceVO) GetAdoptedTime() int64`

GetAdoptedTime returns the AdoptedTime field if non-nil, zero value otherwise.

### GetAdoptedTimeOk

`func (o *DeviceVO) GetAdoptedTimeOk() (*int64, bool)`

GetAdoptedTimeOk returns a tuple with the AdoptedTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdoptedTime

`func (o *DeviceVO) SetAdoptedTime(v int64)`

SetAdoptedTime sets AdoptedTime field to given value.

### HasAdoptedTime

`func (o *DeviceVO) HasAdoptedTime() bool`

HasAdoptedTime returns a boolean if a field has been set.

### GetCategory

`func (o *DeviceVO) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *DeviceVO) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *DeviceVO) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *DeviceVO) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetChildrenList

`func (o *DeviceVO) GetChildrenList() []DeviceVO`

GetChildrenList returns the ChildrenList field if non-nil, zero value otherwise.

### GetChildrenListOk

`func (o *DeviceVO) GetChildrenListOk() (*[]DeviceVO, bool)`

GetChildrenListOk returns a tuple with the ChildrenList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChildrenList

`func (o *DeviceVO) SetChildrenList(v []DeviceVO)`

SetChildrenList sets ChildrenList field to given value.

### HasChildrenList

`func (o *DeviceVO) HasChildrenList() bool`

HasChildrenList returns a boolean if a field has been set.

### GetClientNum

`func (o *DeviceVO) GetClientNum() int32`

GetClientNum returns the ClientNum field if non-nil, zero value otherwise.

### GetClientNumOk

`func (o *DeviceVO) GetClientNumOk() (*int32, bool)`

GetClientNumOk returns a tuple with the ClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientNum

`func (o *DeviceVO) SetClientNum(v int32)`

SetClientNum sets ClientNum field to given value.

### HasClientNum

`func (o *DeviceVO) HasClientNum() bool`

HasClientNum returns a boolean if a field has been set.

### GetCombinedGateway

`func (o *DeviceVO) GetCombinedGateway() bool`

GetCombinedGateway returns the CombinedGateway field if non-nil, zero value otherwise.

### GetCombinedGatewayOk

`func (o *DeviceVO) GetCombinedGatewayOk() (*bool, bool)`

GetCombinedGatewayOk returns a tuple with the CombinedGateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCombinedGateway

`func (o *DeviceVO) SetCombinedGateway(v bool)`

SetCombinedGateway sets CombinedGateway field to given value.

### HasCombinedGateway

`func (o *DeviceVO) HasCombinedGateway() bool`

HasCombinedGateway returns a boolean if a field has been set.

### GetCompatible

`func (o *DeviceVO) GetCompatible() int32`

GetCompatible returns the Compatible field if non-nil, zero value otherwise.

### GetCompatibleOk

`func (o *DeviceVO) GetCompatibleOk() (*int32, bool)`

GetCompatibleOk returns a tuple with the Compatible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompatible

`func (o *DeviceVO) SetCompatible(v int32)`

SetCompatible sets Compatible field to given value.

### HasCompatible

`func (o *DeviceVO) HasCompatible() bool`

HasCompatible returns a boolean if a field has been set.

### GetCompoundModel

`func (o *DeviceVO) GetCompoundModel() string`

GetCompoundModel returns the CompoundModel field if non-nil, zero value otherwise.

### GetCompoundModelOk

`func (o *DeviceVO) GetCompoundModelOk() (*string, bool)`

GetCompoundModelOk returns a tuple with the CompoundModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompoundModel

`func (o *DeviceVO) SetCompoundModel(v string)`

SetCompoundModel sets CompoundModel field to given value.

### HasCompoundModel

`func (o *DeviceVO) HasCompoundModel() bool`

HasCompoundModel returns a boolean if a field has been set.

### GetConfigSyncStatus

`func (o *DeviceVO) GetConfigSyncStatus() int32`

GetConfigSyncStatus returns the ConfigSyncStatus field if non-nil, zero value otherwise.

### GetConfigSyncStatusOk

`func (o *DeviceVO) GetConfigSyncStatusOk() (*int32, bool)`

GetConfigSyncStatusOk returns a tuple with the ConfigSyncStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigSyncStatus

`func (o *DeviceVO) SetConfigSyncStatus(v int32)`

SetConfigSyncStatus sets ConfigSyncStatus field to given value.

### HasConfigSyncStatus

`func (o *DeviceVO) HasConfigSyncStatus() bool`

HasConfigSyncStatus returns a boolean if a field has been set.

### GetCpuUtil

`func (o *DeviceVO) GetCpuUtil() int32`

GetCpuUtil returns the CpuUtil field if non-nil, zero value otherwise.

### GetCpuUtilOk

`func (o *DeviceVO) GetCpuUtilOk() (*int32, bool)`

GetCpuUtilOk returns a tuple with the CpuUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpuUtil

`func (o *DeviceVO) SetCpuUtil(v int32)`

SetCpuUtil sets CpuUtil field to given value.

### HasCpuUtil

`func (o *DeviceVO) HasCpuUtil() bool`

HasCpuUtil returns a boolean if a field has been set.

### GetCustomId

`func (o *DeviceVO) GetCustomId() string`

GetCustomId returns the CustomId field if non-nil, zero value otherwise.

### GetCustomIdOk

`func (o *DeviceVO) GetCustomIdOk() (*string, bool)`

GetCustomIdOk returns a tuple with the CustomId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomId

`func (o *DeviceVO) SetCustomId(v string)`

SetCustomId sets CustomId field to given value.

### HasCustomId

`func (o *DeviceVO) HasCustomId() bool`

HasCustomId returns a boolean if a field has been set.

### GetCustomName

`func (o *DeviceVO) GetCustomName() string`

GetCustomName returns the CustomName field if non-nil, zero value otherwise.

### GetCustomNameOk

`func (o *DeviceVO) GetCustomNameOk() (*string, bool)`

GetCustomNameOk returns a tuple with the CustomName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomName

`func (o *DeviceVO) SetCustomName(v string)`

SetCustomName sets CustomName field to given value.

### HasCustomName

`func (o *DeviceVO) HasCustomName() bool`

HasCustomName returns a boolean if a field has been set.

### GetDataFromDb

`func (o *DeviceVO) GetDataFromDb() bool`

GetDataFromDb returns the DataFromDb field if non-nil, zero value otherwise.

### GetDataFromDbOk

`func (o *DeviceVO) GetDataFromDbOk() (*bool, bool)`

GetDataFromDbOk returns a tuple with the DataFromDb field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataFromDb

`func (o *DeviceVO) SetDataFromDb(v bool)`

SetDataFromDb sets DataFromDb field to given value.

### HasDataFromDb

`func (o *DeviceVO) HasDataFromDb() bool`

HasDataFromDb returns a boolean if a field has been set.

### GetDescription

`func (o *DeviceVO) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *DeviceVO) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *DeviceVO) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *DeviceVO) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDeviceId

`func (o *DeviceVO) GetDeviceId() int64`

GetDeviceId returns the DeviceId field if non-nil, zero value otherwise.

### GetDeviceIdOk

`func (o *DeviceVO) GetDeviceIdOk() (*int64, bool)`

GetDeviceIdOk returns a tuple with the DeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceId

`func (o *DeviceVO) SetDeviceId(v int64)`

SetDeviceId sets DeviceId field to given value.

### HasDeviceId

`func (o *DeviceVO) HasDeviceId() bool`

HasDeviceId returns a boolean if a field has been set.

### GetDeviceKey

`func (o *DeviceVO) GetDeviceKey() string`

GetDeviceKey returns the DeviceKey field if non-nil, zero value otherwise.

### GetDeviceKeyOk

`func (o *DeviceVO) GetDeviceKeyOk() (*string, bool)`

GetDeviceKeyOk returns a tuple with the DeviceKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceKey

`func (o *DeviceVO) SetDeviceKey(v string)`

SetDeviceKey sets DeviceKey field to given value.

### HasDeviceKey

`func (o *DeviceVO) HasDeviceKey() bool`

HasDeviceKey returns a boolean if a field has been set.

### GetDeviceSeriesType

`func (o *DeviceVO) GetDeviceSeriesType() int32`

GetDeviceSeriesType returns the DeviceSeriesType field if non-nil, zero value otherwise.

### GetDeviceSeriesTypeOk

`func (o *DeviceVO) GetDeviceSeriesTypeOk() (*int32, bool)`

GetDeviceSeriesTypeOk returns a tuple with the DeviceSeriesType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceSeriesType

`func (o *DeviceVO) SetDeviceSeriesType(v int32)`

SetDeviceSeriesType sets DeviceSeriesType field to given value.

### HasDeviceSeriesType

`func (o *DeviceVO) HasDeviceSeriesType() bool`

HasDeviceSeriesType returns a boolean if a field has been set.

### GetDownload

`func (o *DeviceVO) GetDownload() int64`

GetDownload returns the Download field if non-nil, zero value otherwise.

### GetDownloadOk

`func (o *DeviceVO) GetDownloadOk() (*int64, bool)`

GetDownloadOk returns a tuple with the Download field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownload

`func (o *DeviceVO) SetDownload(v int64)`

SetDownload sets Download field to given value.

### HasDownload

`func (o *DeviceVO) HasDownload() bool`

HasDownload returns a boolean if a field has been set.

### GetDueTime

`func (o *DeviceVO) GetDueTime() int64`

GetDueTime returns the DueTime field if non-nil, zero value otherwise.

### GetDueTimeOk

`func (o *DeviceVO) GetDueTimeOk() (*int64, bool)`

GetDueTimeOk returns a tuple with the DueTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDueTime

`func (o *DeviceVO) SetDueTime(v int64)`

SetDueTime sets DueTime field to given value.

### HasDueTime

`func (o *DeviceVO) HasDueTime() bool`

HasDueTime returns a boolean if a field has been set.

### GetDueTimeLeft

`func (o *DeviceVO) GetDueTimeLeft() int64`

GetDueTimeLeft returns the DueTimeLeft field if non-nil, zero value otherwise.

### GetDueTimeLeftOk

`func (o *DeviceVO) GetDueTimeLeftOk() (*int64, bool)`

GetDueTimeLeftOk returns a tuple with the DueTimeLeft field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDueTimeLeft

`func (o *DeviceVO) SetDueTimeLeft(v int64)`

SetDueTimeLeft sets DueTimeLeft field to given value.

### HasDueTimeLeft

`func (o *DeviceVO) HasDueTimeLeft() bool`

HasDueTimeLeft returns a boolean if a field has been set.

### GetDuplex

`func (o *DeviceVO) GetDuplex() int32`

GetDuplex returns the Duplex field if non-nil, zero value otherwise.

### GetDuplexOk

`func (o *DeviceVO) GetDuplexOk() (*int32, bool)`

GetDuplexOk returns a tuple with the Duplex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplex

`func (o *DeviceVO) SetDuplex(v int32)`

SetDuplex sets Duplex field to given value.

### HasDuplex

`func (o *DeviceVO) HasDuplex() bool`

HasDuplex returns a boolean if a field has been set.

### GetEcspFirstVersion

`func (o *DeviceVO) GetEcspFirstVersion() int32`

GetEcspFirstVersion returns the EcspFirstVersion field if non-nil, zero value otherwise.

### GetEcspFirstVersionOk

`func (o *DeviceVO) GetEcspFirstVersionOk() (*int32, bool)`

GetEcspFirstVersionOk returns a tuple with the EcspFirstVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEcspFirstVersion

`func (o *DeviceVO) SetEcspFirstVersion(v int32)`

SetEcspFirstVersion sets EcspFirstVersion field to given value.

### HasEcspFirstVersion

`func (o *DeviceVO) HasEcspFirstVersion() bool`

HasEcspFirstVersion returns a boolean if a field has been set.

### GetEos

`func (o *DeviceVO) GetEos() int64`

GetEos returns the Eos field if non-nil, zero value otherwise.

### GetEosOk

`func (o *DeviceVO) GetEosOk() (*int64, bool)`

GetEosOk returns a tuple with the Eos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEos

`func (o *DeviceVO) SetEos(v int64)`

SetEos sets Eos field to given value.

### HasEos

`func (o *DeviceVO) HasEos() bool`

HasEos returns a boolean if a field has been set.

### GetEost

`func (o *DeviceVO) GetEost() int64`

GetEost returns the Eost field if non-nil, zero value otherwise.

### GetEostOk

`func (o *DeviceVO) GetEostOk() (*int64, bool)`

GetEostOk returns a tuple with the Eost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEost

`func (o *DeviceVO) SetEost(v int64)`

SetEost sets Eost field to given value.

### HasEost

`func (o *DeviceVO) HasEost() bool`

HasEost returns a boolean if a field has been set.

### GetEs

`func (o *DeviceVO) GetEs() bool`

GetEs returns the Es field if non-nil, zero value otherwise.

### GetEsOk

`func (o *DeviceVO) GetEsOk() (*bool, bool)`

GetEsOk returns a tuple with the Es field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEs

`func (o *DeviceVO) SetEs(v bool)`

SetEs sets Es field to given value.

### HasEs

`func (o *DeviceVO) HasEs() bool`

HasEs returns a boolean if a field has been set.

### GetFactory

`func (o *DeviceVO) GetFactory() bool`

GetFactory returns the Factory field if non-nil, zero value otherwise.

### GetFactoryOk

`func (o *DeviceVO) GetFactoryOk() (*bool, bool)`

GetFactoryOk returns a tuple with the Factory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFactory

`func (o *DeviceVO) SetFactory(v bool)`

SetFactory sets Factory field to given value.

### HasFactory

`func (o *DeviceVO) HasFactory() bool`

HasFactory returns a boolean if a field has been set.

### GetFeatureLimit

`func (o *DeviceVO) GetFeatureLimit() ApFeatureLimitVO`

GetFeatureLimit returns the FeatureLimit field if non-nil, zero value otherwise.

### GetFeatureLimitOk

`func (o *DeviceVO) GetFeatureLimitOk() (*ApFeatureLimitVO, bool)`

GetFeatureLimitOk returns a tuple with the FeatureLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeatureLimit

`func (o *DeviceVO) SetFeatureLimit(v ApFeatureLimitVO)`

SetFeatureLimit sets FeatureLimit field to given value.

### HasFeatureLimit

`func (o *DeviceVO) HasFeatureLimit() bool`

HasFeatureLimit returns a boolean if a field has been set.

### GetFirmwareVersion

`func (o *DeviceVO) GetFirmwareVersion() string`

GetFirmwareVersion returns the FirmwareVersion field if non-nil, zero value otherwise.

### GetFirmwareVersionOk

`func (o *DeviceVO) GetFirmwareVersionOk() (*string, bool)`

GetFirmwareVersionOk returns a tuple with the FirmwareVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirmwareVersion

`func (o *DeviceVO) SetFirmwareVersion(v string)`

SetFirmwareVersion sets FirmwareVersion field to given value.

### HasFirmwareVersion

`func (o *DeviceVO) HasFirmwareVersion() bool`

HasFirmwareVersion returns a boolean if a field has been set.

### GetFwDownload

`func (o *DeviceVO) GetFwDownload() bool`

GetFwDownload returns the FwDownload field if non-nil, zero value otherwise.

### GetFwDownloadOk

`func (o *DeviceVO) GetFwDownloadOk() (*bool, bool)`

GetFwDownloadOk returns a tuple with the FwDownload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFwDownload

`func (o *DeviceVO) SetFwDownload(v bool)`

SetFwDownload sets FwDownload field to given value.

### HasFwDownload

`func (o *DeviceVO) HasFwDownload() bool`

HasFwDownload returns a boolean if a field has been set.

### GetHealthScore

`func (o *DeviceVO) GetHealthScore() int32`

GetHealthScore returns the HealthScore field if non-nil, zero value otherwise.

### GetHealthScoreOk

`func (o *DeviceVO) GetHealthScoreOk() (*int32, bool)`

GetHealthScoreOk returns a tuple with the HealthScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHealthScore

`func (o *DeviceVO) SetHealthScore(v int32)`

SetHealthScore sets HealthScore field to given value.

### HasHealthScore

`func (o *DeviceVO) HasHealthScore() bool`

HasHealthScore returns a boolean if a field has been set.

### GetHealthScoreTime

`func (o *DeviceVO) GetHealthScoreTime() int64`

GetHealthScoreTime returns the HealthScoreTime field if non-nil, zero value otherwise.

### GetHealthScoreTimeOk

`func (o *DeviceVO) GetHealthScoreTimeOk() (*int64, bool)`

GetHealthScoreTimeOk returns a tuple with the HealthScoreTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHealthScoreTime

`func (o *DeviceVO) SetHealthScoreTime(v int64)`

SetHealthScoreTime sets HealthScoreTime field to given value.

### HasHealthScoreTime

`func (o *DeviceVO) HasHealthScoreTime() bool`

HasHealthScoreTime returns a boolean if a field has been set.

### GetHwVersion

`func (o *DeviceVO) GetHwVersion() string`

GetHwVersion returns the HwVersion field if non-nil, zero value otherwise.

### GetHwVersionOk

`func (o *DeviceVO) GetHwVersionOk() (*string, bool)`

GetHwVersionOk returns a tuple with the HwVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHwVersion

`func (o *DeviceVO) SetHwVersion(v string)`

SetHwVersion sets HwVersion field to given value.

### HasHwVersion

`func (o *DeviceVO) HasHwVersion() bool`

HasHwVersion returns a boolean if a field has been set.

### GetInWhitelist

`func (o *DeviceVO) GetInWhitelist() bool`

GetInWhitelist returns the InWhitelist field if non-nil, zero value otherwise.

### GetInWhitelistOk

`func (o *DeviceVO) GetInWhitelistOk() (*bool, bool)`

GetInWhitelistOk returns a tuple with the InWhitelist field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInWhitelist

`func (o *DeviceVO) SetInWhitelist(v bool)`

SetInWhitelist sets InWhitelist field to given value.

### HasInWhitelist

`func (o *DeviceVO) HasInWhitelist() bool`

HasInWhitelist returns a boolean if a field has been set.

### GetIncidents

`func (o *DeviceVO) GetIncidents() int32`

GetIncidents returns the Incidents field if non-nil, zero value otherwise.

### GetIncidentsOk

`func (o *DeviceVO) GetIncidentsOk() (*int32, bool)`

GetIncidentsOk returns a tuple with the Incidents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncidents

`func (o *DeviceVO) SetIncidents(v int32)`

SetIncidents sets Incidents field to given value.

### HasIncidents

`func (o *DeviceVO) HasIncidents() bool`

HasIncidents returns a boolean if a field has been set.

### GetIp

`func (o *DeviceVO) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *DeviceVO) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *DeviceVO) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *DeviceVO) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetIppt

`func (o *DeviceVO) GetIppt() bool`

GetIppt returns the Ippt field if non-nil, zero value otherwise.

### GetIpptOk

`func (o *DeviceVO) GetIpptOk() (*bool, bool)`

GetIpptOk returns a tuple with the Ippt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIppt

`func (o *DeviceVO) SetIppt(v bool)`

SetIppt sets Ippt field to given value.

### HasIppt

`func (o *DeviceVO) HasIppt() bool`

HasIppt returns a boolean if a field has been set.

### GetIpptPreconfig

`func (o *DeviceVO) GetIpptPreconfig() bool`

GetIpptPreconfig returns the IpptPreconfig field if non-nil, zero value otherwise.

### GetIpptPreconfigOk

`func (o *DeviceVO) GetIpptPreconfigOk() (*bool, bool)`

GetIpptPreconfigOk returns a tuple with the IpptPreconfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpptPreconfig

`func (o *DeviceVO) SetIpptPreconfig(v bool)`

SetIpptPreconfig sets IpptPreconfig field to given value.

### HasIpptPreconfig

`func (o *DeviceVO) HasIpptPreconfig() bool`

HasIpptPreconfig returns a boolean if a field has been set.

### GetIpv6List

`func (o *DeviceVO) GetIpv6List() []string`

GetIpv6List returns the Ipv6List field if non-nil, zero value otherwise.

### GetIpv6ListOk

`func (o *DeviceVO) GetIpv6ListOk() (*[]string, bool)`

GetIpv6ListOk returns a tuple with the Ipv6List field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6List

`func (o *DeviceVO) SetIpv6List(v []string)`

SetIpv6List sets Ipv6List field to given value.

### HasIpv6List

`func (o *DeviceVO) HasIpv6List() bool`

HasIpv6List returns a boolean if a field has been set.

### GetLastSeen

`func (o *DeviceVO) GetLastSeen() int64`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *DeviceVO) GetLastSeenOk() (*int64, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *DeviceVO) SetLastSeen(v int64)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *DeviceVO) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.

### GetLatestVersion

`func (o *DeviceVO) GetLatestVersion() string`

GetLatestVersion returns the LatestVersion field if non-nil, zero value otherwise.

### GetLatestVersionOk

`func (o *DeviceVO) GetLatestVersionOk() (*string, bool)`

GetLatestVersionOk returns a tuple with the LatestVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatestVersion

`func (o *DeviceVO) SetLatestVersion(v string)`

SetLatestVersion sets LatestVersion field to given value.

### HasLatestVersion

`func (o *DeviceVO) HasLatestVersion() bool`

HasLatestVersion returns a boolean if a field has been set.

### GetLicenseStatus

`func (o *DeviceVO) GetLicenseStatus() int32`

GetLicenseStatus returns the LicenseStatus field if non-nil, zero value otherwise.

### GetLicenseStatusOk

`func (o *DeviceVO) GetLicenseStatusOk() (*int32, bool)`

GetLicenseStatusOk returns a tuple with the LicenseStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseStatus

`func (o *DeviceVO) SetLicenseStatus(v int32)`

SetLicenseStatus sets LicenseStatus field to given value.

### HasLicenseStatus

`func (o *DeviceVO) HasLicenseStatus() bool`

HasLicenseStatus returns a boolean if a field has been set.

### GetLicenseUnbindingLimit

`func (o *DeviceVO) GetLicenseUnbindingLimit() int32`

GetLicenseUnbindingLimit returns the LicenseUnbindingLimit field if non-nil, zero value otherwise.

### GetLicenseUnbindingLimitOk

`func (o *DeviceVO) GetLicenseUnbindingLimitOk() (*int32, bool)`

GetLicenseUnbindingLimitOk returns a tuple with the LicenseUnbindingLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseUnbindingLimit

`func (o *DeviceVO) SetLicenseUnbindingLimit(v int32)`

SetLicenseUnbindingLimit sets LicenseUnbindingLimit field to given value.

### HasLicenseUnbindingLimit

`func (o *DeviceVO) HasLicenseUnbindingLimit() bool`

HasLicenseUnbindingLimit returns a boolean if a field has been set.

### GetLinkSpeed

`func (o *DeviceVO) GetLinkSpeed() int32`

GetLinkSpeed returns the LinkSpeed field if non-nil, zero value otherwise.

### GetLinkSpeedOk

`func (o *DeviceVO) GetLinkSpeedOk() (*int32, bool)`

GetLinkSpeedOk returns a tuple with the LinkSpeed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkSpeed

`func (o *DeviceVO) SetLinkSpeed(v int32)`

SetLinkSpeed sets LinkSpeed field to given value.

### HasLinkSpeed

`func (o *DeviceVO) HasLinkSpeed() bool`

HasLinkSpeed returns a boolean if a field has been set.

### GetLocateEnable

`func (o *DeviceVO) GetLocateEnable() bool`

GetLocateEnable returns the LocateEnable field if non-nil, zero value otherwise.

### GetLocateEnableOk

`func (o *DeviceVO) GetLocateEnableOk() (*bool, bool)`

GetLocateEnableOk returns a tuple with the LocateEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocateEnable

`func (o *DeviceVO) SetLocateEnable(v bool)`

SetLocateEnable sets LocateEnable field to given value.

### HasLocateEnable

`func (o *DeviceVO) HasLocateEnable() bool`

HasLocateEnable returns a boolean if a field has been set.

### GetLocation

`func (o *DeviceVO) GetLocation() LocationVO`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *DeviceVO) GetLocationOk() (*LocationVO, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *DeviceVO) SetLocation(v LocationVO)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *DeviceVO) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetLongTermStatus

`func (o *DeviceVO) GetLongTermStatus() int32`

GetLongTermStatus returns the LongTermStatus field if non-nil, zero value otherwise.

### GetLongTermStatusOk

`func (o *DeviceVO) GetLongTermStatusOk() (*int32, bool)`

GetLongTermStatusOk returns a tuple with the LongTermStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLongTermStatus

`func (o *DeviceVO) SetLongTermStatus(v int32)`

SetLongTermStatus sets LongTermStatus field to given value.

### HasLongTermStatus

`func (o *DeviceVO) HasLongTermStatus() bool`

HasLongTermStatus returns a boolean if a field has been set.

### GetMac

`func (o *DeviceVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *DeviceVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *DeviceVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *DeviceVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetMemUtil

`func (o *DeviceVO) GetMemUtil() int32`

GetMemUtil returns the MemUtil field if non-nil, zero value otherwise.

### GetMemUtilOk

`func (o *DeviceVO) GetMemUtilOk() (*int32, bool)`

GetMemUtilOk returns a tuple with the MemUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemUtil

`func (o *DeviceVO) SetMemUtil(v int32)`

SetMemUtil sets MemUtil field to given value.

### HasMemUtil

`func (o *DeviceVO) HasMemUtil() bool`

HasMemUtil returns a boolean if a field has been set.

### GetModel

`func (o *DeviceVO) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *DeviceVO) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *DeviceVO) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *DeviceVO) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *DeviceVO) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *DeviceVO) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *DeviceVO) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *DeviceVO) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetName

`func (o *DeviceVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DeviceVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DeviceVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DeviceVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNeedUpgrade

`func (o *DeviceVO) GetNeedUpgrade() bool`

GetNeedUpgrade returns the NeedUpgrade field if non-nil, zero value otherwise.

### GetNeedUpgradeOk

`func (o *DeviceVO) GetNeedUpgradeOk() (*bool, bool)`

GetNeedUpgradeOk returns a tuple with the NeedUpgrade field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNeedUpgrade

`func (o *DeviceVO) SetNeedUpgrade(v bool)`

SetNeedUpgrade sets NeedUpgrade field to given value.

### HasNeedUpgrade

`func (o *DeviceVO) HasNeedUpgrade() bool`

HasNeedUpgrade returns a boolean if a field has been set.

### GetOnlineUpgradeStatus

`func (o *DeviceVO) GetOnlineUpgradeStatus() int32`

GetOnlineUpgradeStatus returns the OnlineUpgradeStatus field if non-nil, zero value otherwise.

### GetOnlineUpgradeStatusOk

`func (o *DeviceVO) GetOnlineUpgradeStatusOk() (*int32, bool)`

GetOnlineUpgradeStatusOk returns a tuple with the OnlineUpgradeStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnlineUpgradeStatus

`func (o *DeviceVO) SetOnlineUpgradeStatus(v int32)`

SetOnlineUpgradeStatus sets OnlineUpgradeStatus field to given value.

### HasOnlineUpgradeStatus

`func (o *DeviceVO) HasOnlineUpgradeStatus() bool`

HasOnlineUpgradeStatus returns a boolean if a field has been set.

### GetOutOfSync

`func (o *DeviceVO) GetOutOfSync() int32`

GetOutOfSync returns the OutOfSync field if non-nil, zero value otherwise.

### GetOutOfSyncOk

`func (o *DeviceVO) GetOutOfSyncOk() (*int32, bool)`

GetOutOfSyncOk returns a tuple with the OutOfSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutOfSync

`func (o *DeviceVO) SetOutOfSync(v int32)`

SetOutOfSync sets OutOfSync field to given value.

### HasOutOfSync

`func (o *DeviceVO) HasOutOfSync() bool`

HasOutOfSync returns a boolean if a field has been set.

### GetPackageCaptureStatus

`func (o *DeviceVO) GetPackageCaptureStatus() int32`

GetPackageCaptureStatus returns the PackageCaptureStatus field if non-nil, zero value otherwise.

### GetPackageCaptureStatusOk

`func (o *DeviceVO) GetPackageCaptureStatusOk() (*int32, bool)`

GetPackageCaptureStatusOk returns a tuple with the PackageCaptureStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPackageCaptureStatus

`func (o *DeviceVO) SetPackageCaptureStatus(v int32)`

SetPackageCaptureStatus sets PackageCaptureStatus field to given value.

### HasPackageCaptureStatus

`func (o *DeviceVO) HasPackageCaptureStatus() bool`

HasPackageCaptureStatus returns a boolean if a field has been set.

### GetPowerInsufficientTips

`func (o *DeviceVO) GetPowerInsufficientTips() string`

GetPowerInsufficientTips returns the PowerInsufficientTips field if non-nil, zero value otherwise.

### GetPowerInsufficientTipsOk

`func (o *DeviceVO) GetPowerInsufficientTipsOk() (*string, bool)`

GetPowerInsufficientTipsOk returns a tuple with the PowerInsufficientTips field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPowerInsufficientTips

`func (o *DeviceVO) SetPowerInsufficientTips(v string)`

SetPowerInsufficientTips sets PowerInsufficientTips field to given value.

### HasPowerInsufficientTips

`func (o *DeviceVO) HasPowerInsufficientTips() bool`

HasPowerInsufficientTips returns a boolean if a field has been set.

### GetPowerMode

`func (o *DeviceVO) GetPowerMode() int32`

GetPowerMode returns the PowerMode field if non-nil, zero value otherwise.

### GetPowerModeOk

`func (o *DeviceVO) GetPowerModeOk() (*int32, bool)`

GetPowerModeOk returns a tuple with the PowerMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPowerMode

`func (o *DeviceVO) SetPowerMode(v int32)`

SetPowerMode sets PowerMode field to given value.

### HasPowerMode

`func (o *DeviceVO) HasPowerMode() bool`

HasPowerMode returns a boolean if a field has been set.

### GetPowerModeList

`func (o *DeviceVO) GetPowerModeList() []int32`

GetPowerModeList returns the PowerModeList field if non-nil, zero value otherwise.

### GetPowerModeListOk

`func (o *DeviceVO) GetPowerModeListOk() (*[]int32, bool)`

GetPowerModeListOk returns a tuple with the PowerModeList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPowerModeList

`func (o *DeviceVO) SetPowerModeList(v []int32)`

SetPowerModeList sets PowerModeList field to given value.

### HasPowerModeList

`func (o *DeviceVO) HasPowerModeList() bool`

HasPowerModeList returns a boolean if a field has been set.

### GetPowerStatus

`func (o *DeviceVO) GetPowerStatus() int32`

GetPowerStatus returns the PowerStatus field if non-nil, zero value otherwise.

### GetPowerStatusOk

`func (o *DeviceVO) GetPowerStatusOk() (*int32, bool)`

GetPowerStatusOk returns a tuple with the PowerStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPowerStatus

`func (o *DeviceVO) SetPowerStatus(v int32)`

SetPowerStatus sets PowerStatus field to given value.

### HasPowerStatus

`func (o *DeviceVO) HasPowerStatus() bool`

HasPowerStatus returns a boolean if a field has been set.

### GetPreConfigErrorCode

`func (o *DeviceVO) GetPreConfigErrorCode() int32`

GetPreConfigErrorCode returns the PreConfigErrorCode field if non-nil, zero value otherwise.

### GetPreConfigErrorCodeOk

`func (o *DeviceVO) GetPreConfigErrorCodeOk() (*int32, bool)`

GetPreConfigErrorCodeOk returns a tuple with the PreConfigErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreConfigErrorCode

`func (o *DeviceVO) SetPreConfigErrorCode(v int32)`

SetPreConfigErrorCode sets PreConfigErrorCode field to given value.

### HasPreConfigErrorCode

`func (o *DeviceVO) HasPreConfigErrorCode() bool`

HasPreConfigErrorCode returns a boolean if a field has been set.

### GetPreConfigRetryType

`func (o *DeviceVO) GetPreConfigRetryType() int32`

GetPreConfigRetryType returns the PreConfigRetryType field if non-nil, zero value otherwise.

### GetPreConfigRetryTypeOk

`func (o *DeviceVO) GetPreConfigRetryTypeOk() (*int32, bool)`

GetPreConfigRetryTypeOk returns a tuple with the PreConfigRetryType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreConfigRetryType

`func (o *DeviceVO) SetPreConfigRetryType(v int32)`

SetPreConfigRetryType sets PreConfigRetryType field to given value.

### HasPreConfigRetryType

`func (o *DeviceVO) HasPreConfigRetryType() bool`

HasPreConfigRetryType returns a boolean if a field has been set.

### GetPublicIp

`func (o *DeviceVO) GetPublicIp() string`

GetPublicIp returns the PublicIp field if non-nil, zero value otherwise.

### GetPublicIpOk

`func (o *DeviceVO) GetPublicIpOk() (*string, bool)`

GetPublicIpOk returns a tuple with the PublicIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIp

`func (o *DeviceVO) SetPublicIp(v string)`

SetPublicIp sets PublicIp field to given value.

### HasPublicIp

`func (o *DeviceVO) HasPublicIp() bool`

HasPublicIp returns a boolean if a field has been set.

### GetReplaceDeviceInfo

`func (o *DeviceVO) GetReplaceDeviceInfo() DeviceReplaceSettingVO`

GetReplaceDeviceInfo returns the ReplaceDeviceInfo field if non-nil, zero value otherwise.

### GetReplaceDeviceInfoOk

`func (o *DeviceVO) GetReplaceDeviceInfoOk() (*DeviceReplaceSettingVO, bool)`

GetReplaceDeviceInfoOk returns a tuple with the ReplaceDeviceInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplaceDeviceInfo

`func (o *DeviceVO) SetReplaceDeviceInfo(v DeviceReplaceSettingVO)`

SetReplaceDeviceInfo sets ReplaceDeviceInfo field to given value.

### HasReplaceDeviceInfo

`func (o *DeviceVO) HasReplaceDeviceInfo() bool`

HasReplaceDeviceInfo returns a boolean if a field has been set.

### GetResource

`func (o *DeviceVO) GetResource() int32`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *DeviceVO) GetResourceOk() (*int32, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *DeviceVO) SetResource(v int32)`

SetResource sets Resource field to given value.

### HasResource

`func (o *DeviceVO) HasResource() bool`

HasResource returns a boolean if a field has been set.

### GetShowModel

`func (o *DeviceVO) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *DeviceVO) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *DeviceVO) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *DeviceVO) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetSite

`func (o *DeviceVO) GetSite() string`

GetSite returns the Site field if non-nil, zero value otherwise.

### GetSiteOk

`func (o *DeviceVO) GetSiteOk() (*string, bool)`

GetSiteOk returns a tuple with the Site field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSite

`func (o *DeviceVO) SetSite(v string)`

SetSite sets Site field to given value.

### HasSite

`func (o *DeviceVO) HasSite() bool`

HasSite returns a boolean if a field has been set.

### GetSiteName

`func (o *DeviceVO) GetSiteName() string`

GetSiteName returns the SiteName field if non-nil, zero value otherwise.

### GetSiteNameOk

`func (o *DeviceVO) GetSiteNameOk() (*string, bool)`

GetSiteNameOk returns a tuple with the SiteName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteName

`func (o *DeviceVO) SetSiteName(v string)`

SetSiteName sets SiteName field to given value.

### HasSiteName

`func (o *DeviceVO) HasSiteName() bool`

HasSiteName returns a boolean if a field has been set.

### GetSn

`func (o *DeviceVO) GetSn() string`

GetSn returns the Sn field if non-nil, zero value otherwise.

### GetSnOk

`func (o *DeviceVO) GetSnOk() (*string, bool)`

GetSnOk returns a tuple with the Sn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSn

`func (o *DeviceVO) SetSn(v string)`

SetSn sets Sn field to given value.

### HasSn

`func (o *DeviceVO) HasSn() bool`

HasSn returns a boolean if a field has been set.

### GetSpecialModel

`func (o *DeviceVO) GetSpecialModel() string`

GetSpecialModel returns the SpecialModel field if non-nil, zero value otherwise.

### GetSpecialModelOk

`func (o *DeviceVO) GetSpecialModelOk() (*string, bool)`

GetSpecialModelOk returns a tuple with the SpecialModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpecialModel

`func (o *DeviceVO) SetSpecialModel(v string)`

SetSpecialModel sets SpecialModel field to given value.

### HasSpecialModel

`func (o *DeviceVO) HasSpecialModel() bool`

HasSpecialModel returns a boolean if a field has been set.

### GetStatus

`func (o *DeviceVO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DeviceVO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DeviceVO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DeviceVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusCategory

`func (o *DeviceVO) GetStatusCategory() int32`

GetStatusCategory returns the StatusCategory field if non-nil, zero value otherwise.

### GetStatusCategoryOk

`func (o *DeviceVO) GetStatusCategoryOk() (*int32, bool)`

GetStatusCategoryOk returns a tuple with the StatusCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusCategory

`func (o *DeviceVO) SetStatusCategory(v int32)`

SetStatusCategory sets StatusCategory field to given value.

### HasStatusCategory

`func (o *DeviceVO) HasStatusCategory() bool`

HasStatusCategory returns a boolean if a field has been set.

### GetSubDevType

`func (o *DeviceVO) GetSubDevType() int32`

GetSubDevType returns the SubDevType field if non-nil, zero value otherwise.

### GetSubDevTypeOk

`func (o *DeviceVO) GetSubDevTypeOk() (*int32, bool)`

GetSubDevTypeOk returns a tuple with the SubDevType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubDevType

`func (o *DeviceVO) SetSubDevType(v int32)`

SetSubDevType sets SubDevType field to given value.

### HasSubDevType

`func (o *DeviceVO) HasSubDevType() bool`

HasSubDevType returns a boolean if a field has been set.

### GetSupportAnomaly

`func (o *DeviceVO) GetSupportAnomaly() bool`

GetSupportAnomaly returns the SupportAnomaly field if non-nil, zero value otherwise.

### GetSupportAnomalyOk

`func (o *DeviceVO) GetSupportAnomalyOk() (*bool, bool)`

GetSupportAnomalyOk returns a tuple with the SupportAnomaly field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportAnomaly

`func (o *DeviceVO) SetSupportAnomaly(v bool)`

SetSupportAnomaly sets SupportAnomaly field to given value.

### HasSupportAnomaly

`func (o *DeviceVO) HasSupportAnomaly() bool`

HasSupportAnomaly returns a boolean if a field has been set.

### GetSupportEsHealth

`func (o *DeviceVO) GetSupportEsHealth() bool`

GetSupportEsHealth returns the SupportEsHealth field if non-nil, zero value otherwise.

### GetSupportEsHealthOk

`func (o *DeviceVO) GetSupportEsHealthOk() (*bool, bool)`

GetSupportEsHealthOk returns a tuple with the SupportEsHealth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportEsHealth

`func (o *DeviceVO) SetSupportEsHealth(v bool)`

SetSupportEsHealth sets SupportEsHealth field to given value.

### HasSupportEsHealth

`func (o *DeviceVO) HasSupportEsHealth() bool`

HasSupportEsHealth returns a boolean if a field has been set.

### GetSupportHealth

`func (o *DeviceVO) GetSupportHealth() bool`

GetSupportHealth returns the SupportHealth field if non-nil, zero value otherwise.

### GetSupportHealthOk

`func (o *DeviceVO) GetSupportHealthOk() (*bool, bool)`

GetSupportHealthOk returns a tuple with the SupportHealth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportHealth

`func (o *DeviceVO) SetSupportHealth(v bool)`

SetSupportHealth sets SupportHealth field to given value.

### HasSupportHealth

`func (o *DeviceVO) HasSupportHealth() bool`

HasSupportHealth returns a boolean if a field has been set.

### GetSupportIppt

`func (o *DeviceVO) GetSupportIppt() bool`

GetSupportIppt returns the SupportIppt field if non-nil, zero value otherwise.

### GetSupportIpptOk

`func (o *DeviceVO) GetSupportIpptOk() (*bool, bool)`

GetSupportIpptOk returns a tuple with the SupportIppt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportIppt

`func (o *DeviceVO) SetSupportIppt(v bool)`

SetSupportIppt sets SupportIppt field to given value.

### HasSupportIppt

`func (o *DeviceVO) HasSupportIppt() bool`

HasSupportIppt returns a boolean if a field has been set.

### GetSupportRunningConfig

`func (o *DeviceVO) GetSupportRunningConfig() bool`

GetSupportRunningConfig returns the SupportRunningConfig field if non-nil, zero value otherwise.

### GetSupportRunningConfigOk

`func (o *DeviceVO) GetSupportRunningConfigOk() (*bool, bool)`

GetSupportRunningConfigOk returns a tuple with the SupportRunningConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRunningConfig

`func (o *DeviceVO) SetSupportRunningConfig(v bool)`

SetSupportRunningConfig sets SupportRunningConfig field to given value.

### HasSupportRunningConfig

`func (o *DeviceVO) HasSupportRunningConfig() bool`

HasSupportRunningConfig returns a boolean if a field has been set.

### GetSwitchConsistent

`func (o *DeviceVO) GetSwitchConsistent() bool`

GetSwitchConsistent returns the SwitchConsistent field if non-nil, zero value otherwise.

### GetSwitchConsistentOk

`func (o *DeviceVO) GetSwitchConsistentOk() (*bool, bool)`

GetSwitchConsistentOk returns a tuple with the SwitchConsistent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSwitchConsistent

`func (o *DeviceVO) SetSwitchConsistent(v bool)`

SetSwitchConsistent sets SwitchConsistent field to given value.

### HasSwitchConsistent

`func (o *DeviceVO) HasSwitchConsistent() bool`

HasSwitchConsistent returns a boolean if a field has been set.

### GetTagName

`func (o *DeviceVO) GetTagName() string`

GetTagName returns the TagName field if non-nil, zero value otherwise.

### GetTagNameOk

`func (o *DeviceVO) GetTagNameOk() (*string, bool)`

GetTagNameOk returns a tuple with the TagName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagName

`func (o *DeviceVO) SetTagName(v string)`

SetTagName sets TagName field to given value.

### HasTagName

`func (o *DeviceVO) HasTagName() bool`

HasTagName returns a boolean if a field has been set.

### GetTagNameList

`func (o *DeviceVO) GetTagNameList() []string`

GetTagNameList returns the TagNameList field if non-nil, zero value otherwise.

### GetTagNameListOk

`func (o *DeviceVO) GetTagNameListOk() (*[]string, bool)`

GetTagNameListOk returns a tuple with the TagNameList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagNameList

`func (o *DeviceVO) SetTagNameList(v []string)`

SetTagNameList sets TagNameList field to given value.

### HasTagNameList

`func (o *DeviceVO) HasTagNameList() bool`

HasTagNameList returns a boolean if a field has been set.

### GetType

`func (o *DeviceVO) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DeviceVO) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DeviceVO) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *DeviceVO) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUplinkDeviceMac

`func (o *DeviceVO) GetUplinkDeviceMac() string`

GetUplinkDeviceMac returns the UplinkDeviceMac field if non-nil, zero value otherwise.

### GetUplinkDeviceMacOk

`func (o *DeviceVO) GetUplinkDeviceMacOk() (*string, bool)`

GetUplinkDeviceMacOk returns a tuple with the UplinkDeviceMac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUplinkDeviceMac

`func (o *DeviceVO) SetUplinkDeviceMac(v string)`

SetUplinkDeviceMac sets UplinkDeviceMac field to given value.

### HasUplinkDeviceMac

`func (o *DeviceVO) HasUplinkDeviceMac() bool`

HasUplinkDeviceMac returns a boolean if a field has been set.

### GetUplinkDeviceName

`func (o *DeviceVO) GetUplinkDeviceName() string`

GetUplinkDeviceName returns the UplinkDeviceName field if non-nil, zero value otherwise.

### GetUplinkDeviceNameOk

`func (o *DeviceVO) GetUplinkDeviceNameOk() (*string, bool)`

GetUplinkDeviceNameOk returns a tuple with the UplinkDeviceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUplinkDeviceName

`func (o *DeviceVO) SetUplinkDeviceName(v string)`

SetUplinkDeviceName sets UplinkDeviceName field to given value.

### HasUplinkDeviceName

`func (o *DeviceVO) HasUplinkDeviceName() bool`

HasUplinkDeviceName returns a boolean if a field has been set.

### GetUplinkDevicePort

`func (o *DeviceVO) GetUplinkDevicePort() string`

GetUplinkDevicePort returns the UplinkDevicePort field if non-nil, zero value otherwise.

### GetUplinkDevicePortOk

`func (o *DeviceVO) GetUplinkDevicePortOk() (*string, bool)`

GetUplinkDevicePortOk returns a tuple with the UplinkDevicePort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUplinkDevicePort

`func (o *DeviceVO) SetUplinkDevicePort(v string)`

SetUplinkDevicePort sets UplinkDevicePort field to given value.

### HasUplinkDevicePort

`func (o *DeviceVO) HasUplinkDevicePort() bool`

HasUplinkDevicePort returns a boolean if a field has been set.

### GetUpload

`func (o *DeviceVO) GetUpload() int64`

GetUpload returns the Upload field if non-nil, zero value otherwise.

### GetUploadOk

`func (o *DeviceVO) GetUploadOk() (*int64, bool)`

GetUploadOk returns a tuple with the Upload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpload

`func (o *DeviceVO) SetUpload(v int64)`

SetUpload sets Upload field to given value.

### HasUpload

`func (o *DeviceVO) HasUpload() bool`

HasUpload returns a boolean if a field has been set.

### GetUptime

`func (o *DeviceVO) GetUptime() string`

GetUptime returns the Uptime field if non-nil, zero value otherwise.

### GetUptimeOk

`func (o *DeviceVO) GetUptimeOk() (*string, bool)`

GetUptimeOk returns a tuple with the Uptime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptime

`func (o *DeviceVO) SetUptime(v string)`

SetUptime sets Uptime field to given value.

### HasUptime

`func (o *DeviceVO) HasUptime() bool`

HasUptime returns a boolean if a field has been set.

### GetUptimeLong

`func (o *DeviceVO) GetUptimeLong() int64`

GetUptimeLong returns the UptimeLong field if non-nil, zero value otherwise.

### GetUptimeLongOk

`func (o *DeviceVO) GetUptimeLongOk() (*int64, bool)`

GetUptimeLongOk returns a tuple with the UptimeLong field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptimeLong

`func (o *DeviceVO) SetUptimeLong(v int64)`

SetUptimeLong sets UptimeLong field to given value.

### HasUptimeLong

`func (o *DeviceVO) HasUptimeLong() bool`

HasUptimeLong returns a boolean if a field has been set.

### GetVersion

`func (o *DeviceVO) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *DeviceVO) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *DeviceVO) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *DeviceVO) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### GetWirelessRouter

`func (o *DeviceVO) GetWirelessRouter() bool`

GetWirelessRouter returns the WirelessRouter field if non-nil, zero value otherwise.

### GetWirelessRouterOk

`func (o *DeviceVO) GetWirelessRouterOk() (*bool, bool)`

GetWirelessRouterOk returns a tuple with the WirelessRouter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWirelessRouter

`func (o *DeviceVO) SetWirelessRouter(v bool)`

SetWirelessRouter sets WirelessRouter field to given value.

### HasWirelessRouter

`func (o *DeviceVO) HasWirelessRouter() bool`

HasWirelessRouter returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


