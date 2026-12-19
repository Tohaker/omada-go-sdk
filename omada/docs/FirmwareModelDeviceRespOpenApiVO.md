# FirmwareModelDeviceRespOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentChannel** | Pointer to **int32** | Firmware release channel, 0: stable, 1: release candidate, 2: beta | [optional] 
**CurrentVersion** | Pointer to **string** | Version of the firmware that the device used. | [optional] 
**DeviceName** | Pointer to **string** | Default uses the MAC address as the name. | [optional] 
**DeviceType** | Pointer to **string** | Device type: ap、gateway、switch、olt | [optional] 
**Id** | Pointer to **string** | Firmware Sign, comprised of hwId + oemId without any space. | [optional] 
**Mac** | Pointer to **string** | Mac address | [optional] 
**Model** | Pointer to **string** | Model, such as EAP225. | [optional] 
**ModelVersion** | Pointer to **string** | Model version of device,for example:3.0 | [optional] 
**ShowModel** | Pointer to **string** | Model complex shown in the front end.Ap：model+(country)+modelVersion,EAP225(EU) v3.0  Gateway/Switch：model+modelVersion,Osg v3.0 | [optional] 
**SiteId** | Pointer to **string** | site ID. | [optional] 
**SiteName** | Pointer to **string** | Site name | [optional] 

## Methods

### NewFirmwareModelDeviceRespOpenApiVO

`func NewFirmwareModelDeviceRespOpenApiVO() *FirmwareModelDeviceRespOpenApiVO`

NewFirmwareModelDeviceRespOpenApiVO instantiates a new FirmwareModelDeviceRespOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFirmwareModelDeviceRespOpenApiVOWithDefaults

`func NewFirmwareModelDeviceRespOpenApiVOWithDefaults() *FirmwareModelDeviceRespOpenApiVO`

NewFirmwareModelDeviceRespOpenApiVOWithDefaults instantiates a new FirmwareModelDeviceRespOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentChannel

`func (o *FirmwareModelDeviceRespOpenApiVO) GetCurrentChannel() int32`

GetCurrentChannel returns the CurrentChannel field if non-nil, zero value otherwise.

### GetCurrentChannelOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetCurrentChannelOk() (*int32, bool)`

GetCurrentChannelOk returns a tuple with the CurrentChannel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentChannel

`func (o *FirmwareModelDeviceRespOpenApiVO) SetCurrentChannel(v int32)`

SetCurrentChannel sets CurrentChannel field to given value.

### HasCurrentChannel

`func (o *FirmwareModelDeviceRespOpenApiVO) HasCurrentChannel() bool`

HasCurrentChannel returns a boolean if a field has been set.

### GetCurrentVersion

`func (o *FirmwareModelDeviceRespOpenApiVO) GetCurrentVersion() string`

GetCurrentVersion returns the CurrentVersion field if non-nil, zero value otherwise.

### GetCurrentVersionOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetCurrentVersionOk() (*string, bool)`

GetCurrentVersionOk returns a tuple with the CurrentVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentVersion

`func (o *FirmwareModelDeviceRespOpenApiVO) SetCurrentVersion(v string)`

SetCurrentVersion sets CurrentVersion field to given value.

### HasCurrentVersion

`func (o *FirmwareModelDeviceRespOpenApiVO) HasCurrentVersion() bool`

HasCurrentVersion returns a boolean if a field has been set.

### GetDeviceName

`func (o *FirmwareModelDeviceRespOpenApiVO) GetDeviceName() string`

GetDeviceName returns the DeviceName field if non-nil, zero value otherwise.

### GetDeviceNameOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetDeviceNameOk() (*string, bool)`

GetDeviceNameOk returns a tuple with the DeviceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceName

`func (o *FirmwareModelDeviceRespOpenApiVO) SetDeviceName(v string)`

SetDeviceName sets DeviceName field to given value.

### HasDeviceName

`func (o *FirmwareModelDeviceRespOpenApiVO) HasDeviceName() bool`

HasDeviceName returns a boolean if a field has been set.

### GetDeviceType

`func (o *FirmwareModelDeviceRespOpenApiVO) GetDeviceType() string`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetDeviceTypeOk() (*string, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *FirmwareModelDeviceRespOpenApiVO) SetDeviceType(v string)`

SetDeviceType sets DeviceType field to given value.

### HasDeviceType

`func (o *FirmwareModelDeviceRespOpenApiVO) HasDeviceType() bool`

HasDeviceType returns a boolean if a field has been set.

### GetId

`func (o *FirmwareModelDeviceRespOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *FirmwareModelDeviceRespOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *FirmwareModelDeviceRespOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMac

`func (o *FirmwareModelDeviceRespOpenApiVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *FirmwareModelDeviceRespOpenApiVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *FirmwareModelDeviceRespOpenApiVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetModel

`func (o *FirmwareModelDeviceRespOpenApiVO) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *FirmwareModelDeviceRespOpenApiVO) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *FirmwareModelDeviceRespOpenApiVO) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *FirmwareModelDeviceRespOpenApiVO) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *FirmwareModelDeviceRespOpenApiVO) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *FirmwareModelDeviceRespOpenApiVO) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetShowModel

`func (o *FirmwareModelDeviceRespOpenApiVO) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *FirmwareModelDeviceRespOpenApiVO) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *FirmwareModelDeviceRespOpenApiVO) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetSiteId

`func (o *FirmwareModelDeviceRespOpenApiVO) GetSiteId() string`

GetSiteId returns the SiteId field if non-nil, zero value otherwise.

### GetSiteIdOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetSiteIdOk() (*string, bool)`

GetSiteIdOk returns a tuple with the SiteId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteId

`func (o *FirmwareModelDeviceRespOpenApiVO) SetSiteId(v string)`

SetSiteId sets SiteId field to given value.

### HasSiteId

`func (o *FirmwareModelDeviceRespOpenApiVO) HasSiteId() bool`

HasSiteId returns a boolean if a field has been set.

### GetSiteName

`func (o *FirmwareModelDeviceRespOpenApiVO) GetSiteName() string`

GetSiteName returns the SiteName field if non-nil, zero value otherwise.

### GetSiteNameOk

`func (o *FirmwareModelDeviceRespOpenApiVO) GetSiteNameOk() (*string, bool)`

GetSiteNameOk returns a tuple with the SiteName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteName

`func (o *FirmwareModelDeviceRespOpenApiVO) SetSiteName(v string)`

SetSiteName sets SiteName field to given value.

### HasSiteName

`func (o *FirmwareModelDeviceRespOpenApiVO) HasSiteName() bool`

HasSiteName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


